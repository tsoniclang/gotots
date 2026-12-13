import { GoString } from "@gotots/runtime/string-value.js";
import {
  GoInterfaceValue,
} from "@gotots/runtime/interface-value.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { GoComplex128 } from "@gotots/runtime/complex.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type {
  bool,
  float64,
  gostring,
  int64,
  uint64,
} from "@gotots/gostdlib/internal/scalars.js";

import { hostInteger, integerFromHost } from "../../host-integer.js";

import { Seq } from "../../../iter.js";
import {
  ChanDir,
  Invalid,
  Kind,
  Method,
  StructField,
  StructTag,
  type Type,
  Value,
} from "../../../reflect.js";
import { ProviderError } from "../../runtime/error.js";
import {
  bindRuntimeTypeResolver,
  bindRuntimeTypeRecorder,
  bindRuntimePointerTypeFactory,
  recordPointerDescriptor,
} from "./runtime-value.js";

export interface RuntimeStructFieldMetadata {
  readonly name: string;
  readonly type: () => Type;
  readonly pkgPath?: string;
  readonly tag?: string;
  readonly offset?: uint64;
  readonly index?: readonly int64[];
  readonly anonymous?: bool;
}

export interface RuntimeMethodMetadata {
  readonly name: string;
  readonly pkgPath: string;
  readonly type: () => Type;
  readonly index: int64;
}

export interface RuntimeTypeMetadata {
  readonly identity: string;
  readonly kind: uint64;
  readonly text: string;
  readonly size: uint64;
  readonly align: int64;
  readonly name?: string;
  readonly pkgPath?: string;
  readonly bits?: int64;
  readonly comparable?: bool;
  readonly length?: int64;
  readonly chanDir?: int64;
  readonly variadic?: bool;
  readonly elem?: () => Type;
  readonly key?: () => Type;
  readonly fields?: readonly RuntimeStructFieldMetadata[];
  readonly methods?: () => readonly RuntimeMethodMetadata[];
  readonly inputs?: () => readonly Type[];
  readonly outputs?: () => readonly Type[];
  readonly methodSet?: string;
  readonly pointerMethodSet?: string;
  readonly pointerInheritsMethods?: bool;
}

export interface RuntimeTypeRegistration {
  readonly dynamicType?: GoInterfaceValue["$go$type"];
  readonly pointerElement?: () => Type;
}

const providerPointerSize: uint64 = 8n;
const providerPointerAlign: int64 = 8n;
const methodIdentityWidth = 14;

const runtimeTypeDynamicType = Object.freeze({ comparable: true });
const runtimeTypesByDynamicType = new Map<
  GoInterfaceValue["$go$type"],
  RuntimeType
>();

export class RuntimeType extends GoInterfaceValue implements Type {
  readonly $go$type = runtimeTypeDynamicType;
  readonly $go$formatString = true;
  private resolvedMetadata?: RuntimeTypeMetadata;
  private resolvedMethodTokens?: readonly object[];
  private resolvedMethods?: ReadonlySet<object>;

  constructor(
    private readonly metadataFactory: () => RuntimeTypeMetadata,
    private readonly methodTokenFactory: () => readonly object[],
    private readonly registration?: RuntimeTypeRegistration,
  ) {
    super();
  }

  get $go$methods(): ReadonlySet<object> {
    this.resolvedMethods ??= new Set(this.methodTokens());
    return this.resolvedMethods;
  }

  private get metadata(): RuntimeTypeMetadata {
    this.resolvedMetadata ??= this.metadataFactory();
    return this.resolvedMetadata;
  }

  private get sourceMethodSet(): string {
    return this.metadata.methodSet ?? "";
  }

  private methodTokens(): readonly object[] {
    this.resolvedMethodTokens ??= this.methodTokenFactory();
    return this.resolvedMethodTokens;
  }

  $go$implements(contract: readonly object[]): boolean {
    return contract.every((token: object): boolean => this.$go$methods.has(token));
  }

  $go$equal(other: GoInterfaceValue): boolean {
    return this === other;
  }

  $go$hash(): number {
    let hash = 2166136261;
    for (let index = 0; index < this.metadata.identity.length; index++) {
      hash ^= this.metadata.identity.charCodeAt(index);
      hash = Math.imul(hash, 16777619);
    }
    return hash >>> 0;
  }

  $go$format(verb: string): string {
    return verb === "T" ? "reflect.rtype" : this.metadata.text;
  }

  Align(): int64 { return this.metadata.align; }

  AssignableTo(target: Type | undefined): bool {
    return this.identical(target);
  }

  Bits(): int64 {
    const bits = this.metadata.bits ?? 0n;
    if (bits === 0n) {
      return invalidTypeOperation(this.metadata.text, "Bits");
    }
    return bits;
  }

  CanSeq(): bool {
    return [17n, 18n, 21n, 22n, 23n, 24n].includes(this.metadata.kind);
  }

  CanSeq2(): bool {
    return [17n, 21n, 23n, 24n].includes(this.metadata.kind);
  }

  ChanDir(): ChanDir {
    if (this.metadata.kind !== 18n) {
      return invalidTypeOperation(this.metadata.text, "ChanDir");
    }
    return new ChanDir(this.metadata.chanDir ?? 0n);
  }

  Comparable(): bool { return this.metadata.comparable ?? true; }

  ConvertibleTo(target: Type | undefined): bool {
    return this.identical(target);
  }

  Elem(): Type | undefined {
    return this.registration?.pointerElement?.() ??
      this.metadata.elem?.() ??
      invalidTypeOperation(this.metadata.text, "Elem");
  }

  Field(index: int64): StructField {
    const fields = this.structFields();
    const ordinal = hostInteger(index);
    const selected = fields[ordinal];
    if (selected === undefined) {
      return invalidTypeOperation(this.metadata.text, "Field");
    }
    return materializeField(selected, ordinal);
  }

  FieldAlign(): int64 { return this.metadata.align; }

  FieldByIndex(index: RuntimeSlice<int64>): StructField {
    let current: Type = this;
    let selected: StructField | undefined;
    for (let position = 0; position < index.length; position++) {
      selected = current.Field(index.get(position));
      if (position + 1 < index.length) {
        current = selected.Type?.Elem() ?? selected.Type ??
          invalidTypeOperation(this.metadata.text, "FieldByIndex");
      }
    }
    return selected ?? invalidTypeOperation(this.metadata.text, "FieldByIndex");
  }

  FieldByName(name: gostring): [StructField, bool] {
    const fields = this.structFields();
    const index = fields.findIndex(
      (field: RuntimeStructFieldMetadata): boolean => field.name === name.text(),
    );
    const selected = fields[index];
    return selected === undefined
      ? [zeroStructField(), false]
      : [materializeField(selected, index), true];
  }

  FieldByNameFunc(
    match: ((name: gostring) => bool) | undefined,
  ): [StructField, bool] {
    if (match === undefined) {
      return invalidTypeOperation(this.metadata.text, "FieldByNameFunc");
    }
    const fields = this.structFields();
    const index = fields.findIndex(
      (field: RuntimeStructFieldMetadata): boolean => match(GoString.fromText(field.name)),
    );
    const selected = fields[index];
    return selected === undefined
      ? [zeroStructField(), false]
      : [materializeField(selected, index), true];
  }

  Fields(): Seq<StructField> {
    const fields = this.structFields();
    return new Seq<StructField>(
      (yieldValue): void => {
        for (let index = 0; index < fields.length; index++) {
          if (yieldValue === undefined) {
            GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
          }
          if (!yieldValue(this.Field(integerFromHost(index)))) return;
        }
      },
    );
  }

  Implements(target: Type | undefined): bool {
    if (!(target instanceof RuntimeType) || target.metadata.kind !== 20n) {
      return invalidTypeOperation(this.metadata.text, "Implements");
    }
    return methodSetIncludes(
      this.sourceMethodSet,
      target.sourceMethodSet,
    );
  }

  In(index: int64): Type | undefined { return sequenceAt(this.inputs(), index, "In"); }
  Ins(): Seq<Type | undefined> { return typeSequence(this.inputs()); }
  IsVariadic(): bool { return this.metadata.variadic ?? false; }

  Key(): Type | undefined {
    return this.metadata.key?.() ?? invalidTypeOperation(this.metadata.text, "Key");
  }

  Kind(): Kind { return this.metadata.kind === 0n ? Invalid : new Kind(this.metadata.kind); }

  Len(): int64 {
    if (this.metadata.kind !== 17n) {
      return invalidTypeOperation(this.metadata.text, "Len");
    }
    return this.metadata.length ?? 0n;
  }

  Method(index: int64): Method {
    const method = this.runtimeMethods()[hostInteger(index)];
    if (method === undefined) {
      return invalidTypeOperation(this.metadata.text, "Method");
    }
    return materializeMethod(method);
  }

  MethodByName(name: gostring): [Method, bool] {
    const method = this.runtimeMethods().find(
      (selected: RuntimeMethodMetadata): boolean => selected.name === name.text(),
    );
    return method === undefined
      ? [zeroMethod(), false]
      : [materializeMethod(method), true];
  }

  Methods(): Seq<Method> {
    const methods = this.runtimeMethods();
    return new Seq<Method>(
      (yieldValue): void => {
        if (yieldValue === undefined) return;
        for (const method of methods) {
          if (!yieldValue(materializeMethod(method))) return;
        }
      },
    );
  }

  Name(): gostring { return GoString.fromText(this.metadata.name ?? ""); }
  NumField(): int64 { return integerFromHost(this.structFields().length); }
  NumIn(): int64 { return integerFromHost(this.inputs().length); }
  NumMethod(): int64 { return integerFromHost(this.runtimeMethods().length); }
  NumOut(): int64 { return integerFromHost(this.outputs().length); }
  Out(index: int64): Type | undefined { return sequenceAt(this.outputs(), index, "Out"); }
  Outs(): Seq<Type | undefined> { return typeSequence(this.outputs()); }

  OverflowComplex(value: GoComplex128): bool {
    const limit = this.metadata.kind === 15n ? 3.4028234663852886e38 : Number.MAX_VALUE;
    return Math.abs(value.real) > limit || Math.abs(value.imag) > limit;
  }

  OverflowFloat(value: float64): bool {
    return this.metadata.kind === 13n && Math.abs(value) > 3.4028234663852886e38;
  }

  OverflowInt(value: int64): bool {
    const bits = hostInteger(this.Bits());
    return value < -(1n << BigInt(bits - 1)) ||
      value >= (1n << BigInt(bits - 1));
  }

  OverflowUint(value: uint64): bool {
    const bits = hostInteger(this.Bits());
    return value < 0n || value >= (1n << BigInt(bits));
  }

  PkgPath(): gostring { return GoString.fromText(this.metadata.pkgPath ?? ""); }
  Size(): uint64 { return this.metadata.size; }
  String(): gostring { return GoString.fromText(this.metadata.text); }

  private inputs(): readonly Type[] { return this.metadata.inputs?.() ?? []; }
  private outputs(): readonly Type[] { return this.metadata.outputs?.() ?? []; }
  private runtimeMethods(): readonly RuntimeMethodMetadata[] {
    return this.metadata.methods?.() ?? [];
  }
  private structFields(): readonly RuntimeStructFieldMetadata[] {
    if (this.metadata.kind !== 25n) {
      return invalidTypeOperation(this.metadata.text, "Field");
    }
    return this.metadata.fields ?? [];
  }

  private identical(target: Type | undefined): target is RuntimeType {
    return target instanceof RuntimeType &&
      this.metadata.identity === target.metadata.identity;
  }

  pointerType(): Type {
    const pointerMethods = this.metadata.pointerInheritsMethods
      ? mergeMethodSets(
          this.sourceMethodSet,
          this.metadata.pointerMethodSet ?? "",
        )
      : (this.metadata.pointerMethodSet ?? "");
    return new RuntimeType(
      () => ({
        identity: `pointer(${this.metadata.identity})`,
        kind: 22n,
        text: `*${this.metadata.text}`,
        size: providerPointerSize,
        align: providerPointerAlign,
        elem: () => this,
        methodSet: pointerMethods,
      }),
      () => this.methodTokens(),
    );
  }
}

function methodSetIncludes(source: string, target: string): bool {
  let sourceOffset = 0;
  let targetOffset = 0;
  while (targetOffset < target.length) {
    if (sourceOffset >= source.length) {
      return false;
    }
    const sourceIdentity = source.slice(
      sourceOffset,
      sourceOffset + methodIdentityWidth,
    );
    const targetIdentity = target.slice(
      targetOffset,
      targetOffset + methodIdentityWidth,
    );
    if (sourceIdentity < targetIdentity) {
      sourceOffset += methodIdentityWidth;
      continue;
    }
    if (sourceIdentity !== targetIdentity) {
      return false;
    }
    sourceOffset += methodIdentityWidth;
    targetOffset += methodIdentityWidth;
  }
  return true;
}

function mergeMethodSets(left: string, right: string): string {
  let leftOffset = 0;
  let rightOffset = 0;
  let merged = "";
  while (leftOffset < left.length || rightOffset < right.length) {
    const leftIdentity = left.slice(
      leftOffset,
      leftOffset + methodIdentityWidth,
    );
    const rightIdentity = right.slice(
      rightOffset,
      rightOffset + methodIdentityWidth,
    );
    if (rightOffset >= right.length ||
      (leftOffset < left.length && leftIdentity < rightIdentity)) {
      merged += leftIdentity;
      leftOffset += methodIdentityWidth;
      continue;
    }
    merged += rightIdentity;
    rightOffset += methodIdentityWidth;
    if (leftIdentity === rightIdentity) {
      leftOffset += methodIdentityWidth;
    }
  }
  return merged;
}

export function createRuntimeType(
  metadata: () => RuntimeTypeMetadata,
  methodTokens: () => readonly object[],
  registration?: RuntimeTypeRegistration,
): RuntimeType {
  if (registration?.dynamicType !== undefined) {
    const current = runtimeTypesByDynamicType.get(registration.dynamicType);
    if (current !== undefined) return current;
  }
  const result = new RuntimeType(metadata, methodTokens, registration);
  if (registration?.dynamicType !== undefined) {
    runtimeTypesByDynamicType.set(registration.dynamicType, result);
  }
  if (registration?.pointerElement !== undefined) {
    recordPointerDescriptor(result, registration.pointerElement);
  }
  return result;
}

export function runtimeTypeOf(
  value: GoInterfaceValue | undefined,
): Type | undefined {
  return value === undefined
    ? undefined
    : runtimeTypesByDynamicType.get(value.$go$type);
}

bindRuntimeTypeResolver((value: GoInterfaceValue): Type | undefined =>
  runtimeTypesByDynamicType.get(value.$go$type),
);

bindRuntimeTypeRecorder((value: GoInterfaceValue, type: Type): void => {
  if (!(type instanceof RuntimeType)) {
    return GoPanic.raiseRuntime("reflect: recorded runtime type is foreign");
  }
  const existing = runtimeTypesByDynamicType.get(value.$go$type);
  if (existing !== undefined && existing !== type) {
    return GoPanic.raiseRuntime("reflect: dynamic type token changed identity");
  }
  runtimeTypesByDynamicType.set(value.$go$type, type);
});

bindRuntimePointerTypeFactory((element: Type): Type | undefined =>
  element instanceof RuntimeType ? element.pointerType() : undefined,
);

function materializeField(
  field: RuntimeStructFieldMetadata,
  ordinal: number,
): StructField {
  return new StructField({
    Name: GoString.fromText(field.name),
    PkgPath: GoString.fromText(field.pkgPath ?? ""),
    Type: field.type(),
    Tag: new StructTag(GoString.fromText(field.tag ?? "")),
    Offset: field.offset ?? 0n,
    Index: RuntimeSlice.literal([...(field.index ?? [integerFromHost(ordinal)])]),
    Anonymous: field.anonymous ?? false,
  });
}

function materializeMethod(method: RuntimeMethodMetadata): Method {
  return new Method({
    Name: GoString.fromText(method.name),
    PkgPath: GoString.fromText(method.pkgPath),
    Type: method.type(),
    Func: invalidRuntimeValue,
    Index: method.index,
  });
}

class InvalidRuntimeValue extends Value {
  constructor() { super(); }
}

const invalidRuntimeValue = new InvalidRuntimeValue();

function zeroStructField(): StructField {
  return new StructField({
    Name: GoString.empty,
    PkgPath: GoString.empty,
    Type: undefined,
    Tag: new StructTag(GoString.empty),
    Offset: 0n,
    Index: RuntimeSlice.nil<int64>(),
    Anonymous: false,
  });
}

function zeroMethod(): Method {
  return new Method({ Name: GoString.empty, PkgPath: GoString.empty, Type: undefined, Func: invalidRuntimeValue, Index: 0n });
}

function sequenceAt(
  values: readonly Type[],
  index: int64,
  operation: string,
): Type {
  const selected = values[hostInteger(index)];
  return selected ?? invalidTypeOperation("func", operation);
}

function typeSequence(values: readonly Type[]): Seq<Type | undefined> {
  return new Seq<Type | undefined>(
    (yieldValue): void => {
      if (yieldValue === undefined) return;
      for (const value of values) {
        if (!yieldValue(value)) return;
      }
    },
  );
}

function invalidTypeOperation(type: string, operation: string): never {
  return GoPanic.raise(
    ProviderError.fromText(`reflect: ${operation} of non-${type} type`),
  );
}
