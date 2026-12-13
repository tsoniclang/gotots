import { GoString } from "@gotots/runtime/string-value.js";
import { fromHostString } from "./internal/portable/utf8/codec.js";
import type { GoComplex128 } from "@gotots/runtime/complex.js";
import type { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type {
  bool,
  float64,
  gostring,
  int,
  int64,
  uint,
  uint8,
  uint64,
  uintptr,
} from "@gotots/gostdlib/internal/scalars.js";

import { hostInteger } from "./internal/host-integer.js";

import {
  getStructTag,
  lookupStructTag,
} from "./internal/portable/reflect/struct-tag.js";
import { ProviderError } from "./internal/runtime/error.js";
import { providerPlaceholder } from "./internal/runtime/placeholder.js";
import type { RawPointer } from "@tsonic/core/types.js";
import {
  pointerDescriptorFor,
  recordRuntimeAddress,
  resolveRuntimeType,
  runtimeValueOperations,
  type RuntimeValueLocation,
  type RuntimeValueOperations,
} from "./internal/portable/reflect/runtime-value.js";
import { type Seq, Seq2 } from "./iter.js";

export class ChanDir {
  constructor(readonly value: int) {}
}

export class Kind {
  constructor(readonly value: uint) {}

  String(): gostring {
    return GoString.fromText(kindNames[hostInteger(this.value)] ?? `Kind(${this.value})`);
  }
}

export const Invalid = new Kind(0n);
export const Bool = new Kind(1n);
export const Int = new Kind(2n);
export const Int8 = new Kind(3n);
export const Int16 = new Kind(4n);
export const Int32 = new Kind(5n);
export const Int64 = new Kind(6n);
export const Uint = new Kind(7n);
export const Uint8 = new Kind(8n);
export const Uint16 = new Kind(9n);
export const Uint32 = new Kind(10n);
export const Uint64 = new Kind(11n);
export const Uintptr = new Kind(12n);
export const Float32 = new Kind(13n);
export const Float64 = new Kind(14n);
export const Complex64 = new Kind(15n);
export const Complex128 = new Kind(16n);
export const Array = new Kind(17n);
export const Chan = new Kind(18n);
export const Func = new Kind(19n);
export const Interface = new Kind(20n);
export const Map = new Kind(21n);
export const Pointer = new Kind(22n);
export const Ptr = Pointer;
export const Slice = new Kind(23n);
export const String = new Kind(24n);
export const Struct = new Kind(25n);
export const UnsafePointer = new Kind(26n);

export class Value {
  protected constructor(
    private stored?: GoInterfaceValue,
    private location?: RuntimeValueLocation,
    private addressable: bool = false,
    private staticType?: Type,
  ) {}

  static $copy(source: Value): Value {
    return new Value(source.stored, source.location, source.addressable, source.staticType);
  }

  static $assign(target: Value, source: Value): void {
    target.stored = source.stored;
    target.location = source.location;
    target.addressable = source.addressable;
    target.staticType = source.staticType;
  }

  // $unbox exposes the canonical interface box to generated support
  // code (type assertions select exact adapters emitter-side).
  $unbox(): GoInterfaceValue | undefined {
    return this.source;
  }

  // source reads live through the location so mutations that replace the
  // represented value (Set, SetLen, Grow, SetBytes) stay visible to every
  // subsequent read of the same Value, exactly like Go's pointer-backed
  // addressable values.
  protected get source(): GoInterfaceValue | undefined {
    return this.location === undefined
      ? this.stored
      : this.location.get();
  }

  private static located(location: RuntimeValueLocation): Value {
    return new LocatedValue(location.get(), location, true);
  }

  static $append(target: Value, values: RuntimeSlice<Value>): Value {
    const operation = target.operations()?.append;
    if (operation === undefined || target.source === undefined) {
      return GoPanic.raise(
        ProviderError.fromText(
          `reflect: call of reflect.Append on ${target.kindText()} Value`,
        ),
      );
    }
    const boxes: Array<GoInterfaceValue | undefined> = [];
    for (let index = 0; index < values.length; index++) {
      const element = values.get(index);
      const box = element.source;
      if (!element.IsValid()) {
        return GoPanic.raise(
          ProviderError.fromText(
            "reflect: call of reflect.Append on zero Value",
          ),
        );
      }
      boxes.push(box);
    }
    return new InterfaceValue(operation(target.source, boxes));
  }

  private resolvedType(): Type | undefined {
    if (this.staticType !== undefined) {
      return this.staticType;
    }
    if (this.location !== undefined) {
      return this.location.type();
    }
    return this.source === undefined
      ? undefined
      : resolveRuntimeType(this.source);
  }

  private operations(): RuntimeValueOperations | undefined {
    return runtimeValueOperations(this.resolvedType());
  }

  private kindText(): string {
    const type = this.resolvedType();
    return type === undefined ? "zero" : `${type.Kind().String().text()}`;
  }

  private operationPanic(operation: string): never {
    return GoPanic.raise(
      ProviderError.fromText(
        `reflect: call of reflect.Value.${operation} on ${this.kindText()} Value`,
      ),
    );
  }

  Addr(): Value {
    if (!this.addressable || this.location === undefined) {
      return GoPanic.raise(
        ProviderError.fromText(
          "reflect.Value.Addr of unaddressable value",
        ),
      );
    }
    const pointerType = pointerDescriptorFor(this.location.type());
    const address = this.location.address;
    if (pointerType === undefined || address === undefined) {
      return GoPanic.raise(
        ProviderError.fromText(
          `reflect.Value.Addr requires a generated address facet for ${this.location.type().String().text()}`,
        ),
      );
    }
    const pointer = address();
    recordRuntimeAddress(pointer, pointerType, this.location);
    return new InterfaceValue(pointer, pointerType);
  }

  Bool(): bool {
    const operation = this.operations()?.bool;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("Bool");
    }
    return operation(this.source);
  }
  Bytes(): RuntimeSlice<uint8> {
    const operations = this.operations();
    const box = this.source;
    if (operations === undefined || box === undefined) {
      return this.operationPanic("Bytes");
    }
    const bytes = operations.bytes;
    if (bytes === undefined) {
      const type = this.resolvedType();
      if (type !== undefined && type.Kind().value === Slice.value) {
        return GoPanic.raise(
          ProviderError.fromText("reflect.Value.Bytes of non-byte slice"),
        );
      }
      return this.operationPanic("Bytes");
    }
    return bytes(box);
  }
  CanAddr(): bool {
    return this.addressable;
  }
  CanInt(): bool {
    return this.operations()?.int !== undefined;
  }
  CanSet(): bool {
    return this.addressable &&
      this.location !== undefined &&
      this.location.settable;
  }
  Cap(): int {
    const operation = this.operations()?.cap;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("Cap");
    }
    return operation(this.source);
  }
  Convert(target: Type | undefined): Value {
    const operations = this.operations();
    const type = this.resolvedType();
    if (operations === undefined || type === undefined) {
      return this.operationPanic("Convert");
    }
    if (target === undefined) {
      return GoPanic.raise(
        ProviderError.fromText("reflect: Value.Convert(nil)"),
      );
    }
    const targetOperations = runtimeValueOperations(target);
    const converted =
      targetOperations === undefined
        ? undefined
        : this.convertedBox(operations, targetOperations);
    if (converted === undefined) {
      return GoPanic.raise(
        ProviderError.fromText(
          `reflect.Value.Convert: value of type ${type.String().text()} cannot be converted to type ${target.String().text()}`,
        ),
      );
    }
    return new InterfaceValue(converted);
  }

  private convertedBox(
    operations: RuntimeValueOperations,
    target: RuntimeValueOperations,
  ): GoInterfaceValue | undefined {
    const box = this.source;
    if (box === undefined) {
      return undefined;
    }
    if (operations.int !== undefined || operations.uint !== undefined) {
      const wide =
        operations.int !== undefined
          ? operations.int(box)
          : operations.uint!(box);
      if (target.boxInt !== undefined) {
        return target.boxInt(wide);
      }
      if (target.boxUint !== undefined) {
        return target.boxUint(wide);
      }
      if (target.boxFloat !== undefined) {
        return target.boxFloat(globalThis.Number(wide));
      }
      if (target.boxString !== undefined) {
        return target.boxString(stringFromRune(wide));
      }
      return undefined;
    }
    if (operations.float !== undefined) {
      const wide = operations.float(box);
      if (target.boxFloat !== undefined) {
        return target.boxFloat(wide);
      }
      if (target.boxInt !== undefined) {
        return target.boxInt(globalThis.BigInt(globalThis.Math.trunc(wide)));
      }
      if (target.boxUint !== undefined) {
        return target.boxUint(globalThis.BigInt(globalThis.Math.trunc(wide)));
      }
      return undefined;
    }
    if (operations.string !== undefined) {
      if (target.boxString !== undefined) {
        return target.boxString(operations.string(box));
      }
      return undefined;
    }
    return undefined;
  }
  Elem(): Value {
    const source = this.source;
    const type = this.resolvedType();
    if (type !== undefined && type.Kind().value === Interface.value) {
      return source === undefined
        ? new InterfaceValue(undefined)
        : new InterfaceValue(source);
    }
    const operation = this.operations()?.elem;
    if (operation === undefined || source === undefined) {
      return this.operationPanic("Elem");
    }
    const location = operation(source);
    return location === undefined
      ? new LocatedValue(undefined)
      : Value.located(location);
  }
  Field(index: int): Value {
    const operations = this.operations();
    const field = operations?.field;
    const count = operations?.numField;
    if (
      field === undefined ||
      count === undefined ||
      this.source === undefined
    ) {
      return this.operationPanic("Field");
    }
    if (index < 0n || index >= count) {
      return GoPanic.raise(
        ProviderError.fromText("reflect: Field index out of range"),
      );
    }
    const location = field(this.source, index);
    return new LocatedValue(location.get(), location, this.addressable);
  }
  Float(): float64 {
    const operation = this.operations()?.float;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("Float");
    }
    return operation(this.source);
  }
  Grow(count: int): void {
    const target = this.settableLocation("Grow");
    const grown = this.operations()?.grown;
    const box = this.source;
    if (grown === undefined || box === undefined) {
      return this.operationPanic("Grow");
    }
    if (count < 0n) {
      return GoPanic.raise(
        ProviderError.fromText("reflect.Value.Grow: negative len"),
      );
    }
    target.set(grown(box, count));
  }
  Index(index: int): Value {
    const type = this.resolvedType();
    const operation = runtimeValueOperations(type)?.index;
    const source = this.source;
    if (operation === undefined || source === undefined) {
      return this.operationPanic("Index");
    }
    const array = type?.Kind().value === Array.value;
    if (index < 0n || index >= this.Len()) {
      return GoPanic.raise(
        ProviderError.fromText(array ? "reflect: array index out of range" : "reflect: slice index out of range"),
      );
    }
    const location = operation(source, index);
    return new LocatedValue(location.get(), location, !array || this.addressable);
  }
  Int(): int64 {
    const operation = this.operations()?.int;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("Int");
    }
    return operation(this.source);
  }

  Interface(): GoInterfaceValue | undefined {
    const box = this.source;
    if (!this.IsValid()) {
      return GoPanic.raise(
        ProviderError.fromText(
          "reflect: call of reflect.Value.Interface on zero Value",
        ),
      );
    }
    const cloned = this.operations()?.cloned;
    if (cloned !== undefined && box !== undefined) {
      return cloned(box);
    }
    const type = this.resolvedType();
    if (
      this.location !== undefined &&
      type !== undefined &&
      type.Kind().value === Struct.value
    ) {
      // An aliasing view must never masquerade as the Go copy.
      return GoPanic.raise(
        ProviderError.fromText(
          `reflect: Value.Interface of ${type.String().text()} requires a generated clone facet`,
        ),
      );
    }
    return box;
  }

  IsNil(): bool {
    const type = this.resolvedType();
    if (type !== undefined && type.Kind().value === Interface.value) {
      return this.source === undefined;
    }
    const operation = this.operations()?.isNil;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("IsNil");
    }
    return operation(this.source);
  }
  IsValid(): bool {
    return this.location !== undefined ||
      this.staticType !== undefined ||
      this.source !== undefined;
  }
  IsZero(): bool {
    const operations = this.operations();
    const box = this.source;
    const type = this.resolvedType();
    if (type !== undefined && type.Kind().value === Interface.value) {
      return box === undefined;
    }
    if (box === undefined) {
      return this.operationPanic("IsZero");
    }
    if (operations?.isZero !== undefined) {
      return operations.isZero(box);
    }
    if (operations?.isNil !== undefined) {
      return operations.isNil(box);
    }
    if (operations?.numField !== undefined && operations.field !== undefined) {
      for (let index: int = 0n; index < operations.numField; index++) {
        if (!this.Field(index).IsZero()) {
          return false;
        }
      }
      return true;
    }
    return this.operationPanic("IsZero");
  }

  Kind(): Kind {
    const type = this.resolvedType();
    if (type === undefined) {
      if (this.source === undefined) {
        return Invalid;
      }
      return GoPanic.raiseRuntime(
        "reflect: value type has no registered canonical descriptor",
      );
    }
    return type.Kind();
  }

  Len(): int {
    const operation = this.operations()?.len;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("Len");
    }
    return operation(this.source);
  }
  MapIndex(key: Value): Value {
    const operation = this.operations()?.mapIndex;
    const box = this.source;
    if (
      operation === undefined ||
      box === undefined ||
      !key.IsValid()
    ) {
      return this.operationPanic("MapIndex");
    }
    const [value, present] = operation(box, key.source);
    if (!present) {
      return new InterfaceValue(undefined);
    }
    const elementType = this.resolvedType()?.Elem();
    if (elementType === undefined) {
      return this.operationPanic("MapIndex");
    }
    return new InterfaceValue(value, elementType);
  }
  MapRange(): MapIter | undefined {
    const operations = this.operations();
    const keys = operations?.mapKeys;
    const lookup = operations?.mapIndex;
    const box = this.source;
    const mapType = this.resolvedType();
    const keyType = mapType?.Key();
    const elementType = mapType?.Elem();
    if (
      keys === undefined ||
      lookup === undefined ||
      box === undefined ||
      keyType === undefined ||
      elementType === undefined
    ) {
      return this.operationPanic("MapRange");
    }
    return new MapIterator(
      keys(box),
      (key) => lookup(box, key),
      keyType,
      elementType,
    );
  }
  Fields(): Seq2<StructField, Value> {
    const descriptor = this.Type();
    if (descriptor.Kind().value !== Struct.value) {
      return GoPanic.raise(ProviderError.fromText(
        "reflect: Fields of non-struct type " + descriptor.String().text(),
      ));
    }
    return new Seq2<StructField, Value>((yieldValue): void => {
      const count = this.NumField();
      for (let index = 0n; index < count; index++) {
        if (yieldValue === undefined) {
          GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
        }
        if (!yieldValue(descriptor.Field(index), this.Field(index))) return;
      }
    });
  }
  NumField(): int {
    const count = this.operations()?.numField;
    if (count === undefined || this.source === undefined) {
      return this.operationPanic("NumField");
    }
    return count;
  }
  Set(value: Value): void {
    const target = this.settableLocation("Set");
    if (!value.IsValid()) {
      return GoPanic.raise(
        ProviderError.fromText("reflect: Set using zero Value argument"),
      );
    }
    const payload = target.type().Kind().value === Interface.value
      ? value.Interface()
      : value.source;
    target.set(payload);
  }

  private settableLocation(operation: string): RuntimeValueLocation {
    if (this.location === undefined || !this.IsValid()) {
      return this.operationPanic(operation);
    }
    if (!this.addressable || !this.location.settable) {
      return GoPanic.raise(
        ProviderError.fromText(
          `reflect: reflect.Value.${operation} using unaddressable value`,
        ),
      );
    }
    return this.location;
  }
  SetBool(value: bool): void {
    const target = this.settableLocation("SetBool");
    const box = this.operations()?.boxBool;
    if (box === undefined) {
      return this.operationPanic("SetBool");
    }
    target.set(box(value));
  }
  SetBytes(value: RuntimeSlice<uint8>): void {
    const target = this.settableLocation("SetBytes");
    const operations = this.operations();
    const box = this.source;
    if (operations === undefined || box === undefined) {
      return this.operationPanic("SetBytes");
    }
    const boxBytes = operations.boxBytes;
    if (boxBytes === undefined) {
      const type = this.resolvedType();
      if (type !== undefined && type.Kind().value === Slice.value) {
        return GoPanic.raise(
          ProviderError.fromText(
            "reflect.Value.SetBytes of non-byte slice",
          ),
        );
      }
      return this.operationPanic("SetBytes");
    }
    target.set(boxBytes(value));
  }
  SetFloat(value: float64): void {
    const target = this.settableLocation("SetFloat");
    const box = this.operations()?.boxFloat;
    if (box === undefined) {
      return this.operationPanic("SetFloat");
    }
    target.set(box(value));
  }
  SetInt(value: int64): void {
    const target = this.settableLocation("SetInt");
    const box = this.operations()?.boxInt;
    if (box === undefined) {
      return this.operationPanic("SetInt");
    }
    target.set(box(value));
  }
  SetIterKey(iterator: MapIter | undefined): void {
    const target = this.settableLocation("SetIterKey");
    const state = mapIteratorState(iterator, "SetIterKey");
    target.set(state.currentKey());
  }
  SetIterValue(iterator: MapIter | undefined): void {
    const target = this.settableLocation("SetIterValue");
    const state = mapIteratorState(iterator, "SetIterValue");
    const [value, present] = state.currentValue();
    if (!present) {
      return GoPanic.raise(
        ProviderError.fromText(
          "reflect: map entry deleted during iteration",
        ),
      );
    }
    target.set(value);
  }
  SetLen(length: int): void {
    const target = this.settableLocation("SetLen");
    const operations = this.operations();
    const resliced = operations?.resliced;
    const capacity = operations?.cap;
    const box = this.source;
    if (
      resliced === undefined ||
      capacity === undefined ||
      box === undefined
    ) {
      return this.operationPanic("SetLen");
    }
    if (length < 0n || length > capacity(box)) {
      return GoPanic.raise(
        ProviderError.fromText(
          "reflect: slice length out of range in SetLen",
        ),
      );
    }
    target.set(resliced(box, length));
  }
  SetMapIndex(key: Value, element: Value): void {
    const operation = this.operations()?.mapStore;
    const box = this.source;
    if (
      operation === undefined ||
      box === undefined ||
      !key.IsValid()
    ) {
      return this.operationPanic("SetMapIndex");
    }
    operation(box, key.source, element.source, !element.IsValid());
  }
  SetString(value: gostring): void {
    const target = this.settableLocation("SetString");
    const box = this.operations()?.boxString;
    if (box === undefined) {
      return this.operationPanic("SetString");
    }
    target.set(box(value));
  }
  SetUint(value: uint64): void {
    const target = this.settableLocation("SetUint");
    const box = this.operations()?.boxUint;
    if (box === undefined) {
      return this.operationPanic("SetUint");
    }
    target.set(box(value));
  }
  SetZero(): void {
    const target = this.settableLocation("SetZero");
    const zero = this.operations()?.zero;
    if (zero === undefined) {
      return this.operationPanic("SetZero");
    }
    target.set(zero());
  }

  String(): gostring {
    if (!this.IsValid()) {
      return GoString.fromText("<invalid Value>");
    }
    const source = this.source;
    const operation = this.operations()?.string;
    if (operation !== undefined && source !== undefined) {
      return operation(source);
    }
    const type = this.resolvedType();
    return GoString.fromText(type === undefined
      ? "<invalid Value>"
      : `<${type.String().text()} Value>`);
  }

  Type(): Type {
    if (!this.IsValid()) {
      return GoPanic.raise(
        ProviderError.fromText(
          "reflect: call of reflect.Value.Type on zero Value",
        ),
      );
    }
    const type = this.resolvedType();
    if (type === undefined) {
      return GoPanic.raiseRuntime(
        "reflect: value type has no registered canonical descriptor",
      );
    }
    return type;
  }
  Uint(): uint64 {
    const operation = this.operations()?.uint;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("Uint");
    }
    return operation(this.source);
  }
  UnsafePointer(): RawPointer | undefined {
    const operation = this.operations()?.unsafePointer;
    if (operation === undefined || this.source === undefined) {
      return this.operationPanic("UnsafePointer");
    }
    return operation(this.source);
  }
}

class InterfaceValue extends Value {
  constructor(source: GoInterfaceValue | undefined, type?: Type) {
    super(source, undefined, false, type);
  }
}

class LocatedValue extends Value {
  constructor(
    source: GoInterfaceValue | undefined,
    location?: RuntimeValueLocation,
    addressable: bool = false,
  ) {
    super(source, location, addressable);
  }
}

export function ValueOf(value: GoInterfaceValue | undefined): Value {
  return new InterfaceValue(value);
}

class MapIterator {
  position = -1;

  constructor(
    public keys: readonly (GoInterfaceValue | undefined)[],
    public valueAt: (
      key: GoInterfaceValue | undefined,
    ) => readonly [GoInterfaceValue | undefined, bool],
    public keyType: Type,
    public elementType: Type,
  ) {}

  $copy(): MapIterator {
    const result = new MapIterator(
      this.keys,
      this.valueAt,
      this.keyType,
      this.elementType,
    );
    result.position = this.position;
    return result;
  }

  currentKey(): GoInterfaceValue | undefined {
    return this.keys[this.position];
  }

  currentValue(): readonly [GoInterfaceValue | undefined, bool] {
    return this.valueAt(this.currentKey());
  }
}

// mapIteratorState validates one positioned live iterator with the exact
// Go panic messages for premature and exhausted access.
function mapIteratorState(
  receiver: MapIterator | undefined,
  operation: string,
): MapIterator {
  if (receiver === undefined) {
    return GoPanic.raiseRuntime(
      "invalid memory address or nil pointer dereference",
    );
  }
  if (receiver.position < 0) {
    return GoPanic.raise(
      ProviderError.fromText(`MapIter.${operation} called before Next`),
    );
  }
  if (receiver.position >= receiver.keys.length) {
    return GoPanic.raise(
      ProviderError.fromText(
        `MapIter.${operation} called on exhausted iterator`,
      ),
    );
  }
  return receiver;
}

export type MapIter = MapIterator;

export const MapIter = Object.freeze({
  Key(receiver: MapIter | undefined): Value {
    const state = mapIteratorState(receiver, "Key");
    return new InterfaceValue(state.currentKey(), state.keyType);
  },
  Next(receiver: MapIter | undefined): bool {
    if (receiver === undefined) {
      return GoPanic.raiseRuntime(
        "invalid memory address or nil pointer dereference",
      );
    }
    if (receiver.position >= receiver.keys.length) {
      return GoPanic.raise(
        ProviderError.fromText("MapIter.Next called on exhausted iterator"),
      );
    }
    receiver.position++;
    while (
      receiver.position < receiver.keys.length &&
      !receiver.currentValue()[1]
    ) {
      receiver.position++;
    }
    return receiver.position < receiver.keys.length;
  },
  Value(receiver: MapIter | undefined): Value {
    const state = mapIteratorState(receiver, "Value");
    const [value, present] = state.currentValue();
    if (!present) {
      return GoPanic.raise(
        ProviderError.fromText(
          "reflect: map entry deleted during iteration",
        ),
      );
    }
    return new InterfaceValue(value, state.elementType);
  },
});

export class Method {
  Name: gostring;
  PkgPath: gostring;
  Type: Type | undefined;
  Func: Value;
  Index: int;

  constructor(fields: {
    Name: gostring;
    PkgPath: gostring;
    Type: Type | undefined;
    Func: Value;
    Index: int;
  }) {
    this.Name = fields.Name;
    this.PkgPath = fields.PkgPath;
    this.Type = fields.Type;
    this.Func = fields.Func;
    this.Index = fields.Index;
  }
}

export class StructField {
  Name: gostring;
  PkgPath: gostring;
  Type: Type | undefined;
  Tag: StructTag;
  Offset: uintptr;
  Index: RuntimeSlice<int>;
  Anonymous: bool;

  constructor(fields: {
    Name: gostring;
    PkgPath: gostring;
    Type: Type | undefined;
    Tag: StructTag;
    Offset: uintptr;
    Index: RuntimeSlice<int>;
    Anonymous: bool;
  }) {
    this.Name = fields.Name;
    this.PkgPath = fields.PkgPath;
    this.Type = fields.Type;
    this.Tag = fields.Tag;
    this.Offset = fields.Offset;
    this.Index = fields.Index;
    this.Anonymous = fields.Anonymous;
  }

  IsExported(): bool {
    return this.PkgPath.text() === "";
  }
}

export class StructTag {
  constructor(readonly value: gostring) {}

  Get(key: gostring): gostring {
    return getStructTag(this.value, key);
  }

  Lookup(key: gostring): [gostring, bool] {
    return lookupStructTag(this.value, key);
  }
}

export interface Type extends GoInterfaceValue {
  Align(): int;
  AssignableTo(u: Type | undefined): bool;
  Bits(): int;
  CanSeq(): bool;
  CanSeq2(): bool;
  ChanDir(): ChanDir;
  Comparable(): bool;
  ConvertibleTo(u: Type | undefined): bool;
  Elem(): Type | undefined;
  Field(i: int): StructField;
  FieldAlign(): int;
  FieldByIndex(index: RuntimeSlice<int>): StructField;
  FieldByName(name: gostring): [StructField, bool];
  FieldByNameFunc(
    match: ((name: gostring) => bool) | undefined,
  ): [StructField, bool];
  Fields(): Seq<StructField>;
  Implements(u: Type | undefined): bool;
  In(i: int): Type | undefined;
  Ins(): Seq<Type | undefined>;
  IsVariadic(): bool;
  Key(): Type | undefined;
  Kind(): Kind;
  Len(): int;
  Method(argument0: int): Method;
  MethodByName(argument0: gostring): [Method, bool];
  Methods(): Seq<Method>;
  Name(): gostring;
  NumField(): int;
  NumIn(): int;
  NumMethod(): int;
  NumOut(): int;
  Out(i: int): Type | undefined;
  Outs(): Seq<Type | undefined>;
  OverflowComplex(x: GoComplex128): bool;
  OverflowFloat(x: float64): bool;
  OverflowInt(x: int64): bool;
  OverflowUint(x: uint64): bool;
  PkgPath(): gostring;
  Size(): uintptr;
  String(): gostring;
}

export function Append(slice: Value, values: RuntimeSlice<Value>): Value {
  return Value.$append(slice, values);
}

export function DeepEqual(
  left: GoInterfaceValue | undefined,
  right: GoInterfaceValue | undefined,
): bool {
  if (left === undefined || right === undefined) {
    return left === right;
  }
  return deepValueEqual(left, right, new globalThis.Map());
}

function deepValueEqual(
  left: GoInterfaceValue,
  right: GoInterfaceValue,
  visited: Map<GoInterfaceValue, Set<GoInterfaceValue>>,
): bool {
  const leftType = resolveRuntimeType(left);
  const rightType = resolveRuntimeType(right);
  if (leftType === undefined || rightType === undefined) {
    return GoPanic.raise(
      ProviderError.fromText(
        "reflect: DeepEqual requires generated reflection metadata for both operands",
      ),
    );
  }
  if (leftType !== rightType) {
    return false;
  }
  const seen = visited.get(left);
  if (seen !== undefined && seen.has(right)) {
    return true;
  }
  const pairs = seen ?? new globalThis.Set<GoInterfaceValue>();
  pairs.add(right);
  visited.set(left, pairs);
  const leftValue = new InterfaceValue(left);
  const rightValue = new InterfaceValue(right);
  const kind = leftType.Kind().value;
  const operations = runtimeValueOperations(leftType);
  if (operations === undefined) {
    return GoPanic.raise(
      ProviderError.fromText(
        `reflect: DeepEqual requires a generated value facet for ${leftType.String().text()}`,
      ),
    );
  }
  if (operations.int !== undefined) {
    return operations.int(left) === operations.int(right);
  }
  if (operations.uint !== undefined) {
    return operations.uint(left) === operations.uint(right);
  }
  if (operations.float !== undefined) {
    return operations.float(left) === operations.float(right);
  }
  if (operations.bool !== undefined) {
    return operations.bool(left) === operations.bool(right);
  }
  if (operations.string !== undefined) {
    return operations.string(left).text() === operations.string(right).text();
  }
  if (kind === Pointer.value) {
    if (leftValue.IsNil() && rightValue.IsNil()) {
      return true;
    }
    if (leftValue.IsNil() || rightValue.IsNil()) {
      return false;
    }
    const leftElem = leftValue.Elem().Interface();
    const rightElem = rightValue.Elem().Interface();
    if (leftElem === undefined || rightElem === undefined) {
      return leftElem === rightElem;
    }
    return deepValueEqual(leftElem, rightElem, visited);
  }
  if (kind === Struct.value) {
    const count = leftValue.NumField();
    for (let index = 0n; index < count; index++) {
      const leftField = leftValue.Field(index).Interface();
      const rightField = rightValue.Field(index).Interface();
      if (leftField === undefined || rightField === undefined) {
        if (leftField !== rightField) {
          return false;
        }
        continue;
      }
      if (!deepValueEqual(leftField, rightField, visited)) {
        return false;
      }
    }
    return true;
  }
  if (kind === Slice.value) {
    if (leftValue.IsNil() !== rightValue.IsNil()) {
      return false;
    }
    const length = leftValue.Len();
    if (length !== rightValue.Len()) {
      return false;
    }
    for (let index = 0n; index < length; index++) {
      const leftElement = leftValue.Index(index).Interface();
      const rightElement = rightValue.Index(index).Interface();
      if (leftElement === undefined || rightElement === undefined) {
        if (leftElement !== rightElement) {
          return false;
        }
        continue;
      }
      if (!deepValueEqual(leftElement, rightElement, visited)) {
        return false;
      }
    }
    return true;
  }
  if (kind === Map.value) {
    if (leftValue.IsNil() !== rightValue.IsNil()) {
      return false;
    }
    if (leftValue.Len() !== rightValue.Len()) {
      return false;
    }
    const iterator = leftValue.MapRange();
    while (MapIter.Next(iterator)) {
      const key = MapIter.Key(iterator);
      const leftElement = MapIter.Value(iterator).Interface();
      const rightEntry = rightValue.MapIndex(key);
      if (!rightEntry.IsValid()) {
        return false;
      }
      const rightElement = rightEntry.Interface();
      if (leftElement === undefined || rightElement === undefined) {
        if (leftElement !== rightElement) {
          return false;
        }
        continue;
      }
      if (!deepValueEqual(leftElement, rightElement, visited)) {
        return false;
      }
    }
    return true;
  }
  return GoPanic.raise(
    ProviderError.fromText(
      `reflect: DeepEqual is not supported for kind ${leftType.Kind().String().text()}`,
    ),
  );
}

export function Indirect(value: Value): Value {
  if (value.Kind().value !== Pointer.value) {
    return value;
  }
  return value.Elem();
}

export function MakeMap(type: Type | undefined): Value {
  if (type === undefined || type.Kind().value !== Map.value) {
    return GoPanic.raise(
      ProviderError.fromText("reflect: MakeMap of non-map type"),
    );
  }
  const operation = runtimeValueOperations(type)?.makeMap;
  if (operation === undefined) {
    return GoPanic.raise(
      ProviderError.fromText(
        `reflect: MakeMap requires a generated value facet for ${type.String().text()}`,
      ),
    );
  }
  return new InterfaceValue(operation());
}

export function MakeSlice(
  type: Type | undefined,
  length: int,
  capacity: int,
): Value {
  if (type === undefined || type.Kind().value !== Slice.value) {
    return GoPanic.raise(
      ProviderError.fromText("reflect: MakeSlice of non-slice type"),
    );
  }
  if (length < 0n) {
    return GoPanic.raise(
      ProviderError.fromText(
        "reflect: negative len argument in call to reflect.MakeSlice",
      ),
    );
  }
  if (capacity < 0n) {
    return GoPanic.raise(
      ProviderError.fromText(
        "reflect: negative cap argument in call to reflect.MakeSlice",
      ),
    );
  }
  if (length > capacity) {
    return GoPanic.raise(
      ProviderError.fromText(
        "reflect: len > cap in call to reflect.MakeSlice",
      ),
    );
  }
  const operation = runtimeValueOperations(type)?.makeSlice;
  if (operation === undefined) {
    return GoPanic.raise(
      ProviderError.fromText(
        `reflect: MakeSlice requires a generated value facet for ${type.String().text()}`,
      ),
    );
  }
  return new InterfaceValue(operation(length, capacity));
}

export function MapOf(
  key: Type | undefined,
  element: Type | undefined,
): Type | undefined {
  return GoPanic.raise(
    ProviderError.fromText(
      `reflect: MapOf requires a generated descriptor for map[${key === undefined ? "?" : key.String().text()}]${element === undefined ? "?" : element.String().text()}`,
    ),
  );
}

export function New(type: Type | undefined): Value {
  if (type === undefined) {
    return GoPanic.raise(ProviderError.fromText("reflect: New(nil)"));
  }
  const pointerType = pointerDescriptorFor(type);
  const operation =
    pointerType === undefined
      ? undefined
      : runtimeValueOperations(pointerType)?.newPointer;
  if (operation === undefined) {
    return GoPanic.raise(
      ProviderError.fromText(
        `reflect: New requires a generated pointer facet for ${type.String().text()}`,
      ),
    );
  }
  return new InterfaceValue(operation());
}

export function PointerTo(type: Type | undefined): Type | undefined {
  if (type === undefined) {
    return GoPanic.raise(ProviderError.fromText("reflect: PointerTo(nil)"));
  }
  const pointerType = pointerDescriptorFor(type);
  if (pointerType === undefined) {
    return GoPanic.raise(
      ProviderError.fromText(
        `reflect: PointerTo requires a generated descriptor for *${type.String().text()}`,
      ),
    );
  }
  return pointerType;
}

export function SliceOf(type: Type | undefined): Type | undefined {
  return GoPanic.raise(
    ProviderError.fromText(
      `reflect: SliceOf requires a generated descriptor for []${type === undefined ? "?" : type.String().text()}`,
    ),
  );
}

export function TypeAssert<T>(_value: Value): [T, bool] {
  return providerPlaceholder("reflect.TypeAssert requires generated reflection metadata");
}

export function TypeFor<T>(): Type | undefined {
  return providerPlaceholder("reflect.TypeFor requires generated reflection metadata");
}

export function TypeOf(_value: GoInterfaceValue | undefined): Type | undefined {
  return providerPlaceholder("reflect.TypeOf requires generated reflection metadata");
}

export function Zero(type: Type | undefined): Value {
  if (type === undefined) {
    return GoPanic.raise(ProviderError.fromText("reflect: Zero(nil)"));
  }
  const operation = runtimeValueOperations(type)?.zero;
  if (operation === undefined) {
    return GoPanic.raise(
      ProviderError.fromText(
        `reflect: Zero requires a generated value facet for ${type.String().text()}`,
      ),
    );
  }
  return new InterfaceValue(operation(), type);
}

// stringFromRune is the exact Go integer-to-string conversion: one rune,
// with values outside the valid Unicode code point range replaced by
// U+FFFD.
function stringFromRune(value: int64 | uint64): gostring {
  const code = globalThis.Number(value);
  if (
    !globalThis.Number.isInteger(code) ||
    code < 0 ||
    code > 0x10ffff ||
    (code >= 0xd800 && code <= 0xdfff)
  ) {
    return fromHostString("\uFFFD");
  }
  return fromHostString(globalThis.String.fromCodePoint(code));
}

const kindNames: readonly string[] = [
  "invalid", "bool", "int", "int8", "int16", "int32", "int64", "uint",
  "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64",
  "complex64", "complex128", "array", "chan", "func", "interface", "map",
  "ptr", "slice", "string", "struct", "unsafe.Pointer",
];
