import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

import { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";

import { type Type, ValueOf } from "../src/reflect.js";
import {
  createRuntimeType,
  runtimeTypeOf,
  type RuntimeTypeMetadata,
} from "../src/internal/portable/reflect/runtime-type.js";
import {
  pointerDescriptorFor,
  registerRuntimeOpaqueStructValueOperations,
  registerRuntimePointerValueOperations,
  registerRuntimeStructValueOperations,
  registerRuntimeValueOperations,
  type RuntimeValueAdapter,
  runtimeValueOperations,
} from "../src/internal/portable/reflect/runtime-value.js";

class DynamicValue extends GoInterfaceValue {
  readonly $go$methods: ReadonlySet<object> = new Set();
  readonly $go$formatString = false;

  constructor(readonly $go$type: { readonly comparable: boolean }) {
    super();
  }

  $go$implements(contract: readonly object[]): boolean {
    return contract.length === 0;
  }

  $go$equal(other: GoInterfaceValue): boolean {
    return this === other;
  }

  $go$hash(): number {
    return 0;
  }

  $go$format(): string {
    return "dynamic value";
  }
}

test("reflection metadata and value operations materialize exactly on demand", () => {
  const dynamicType = Object.freeze({ comparable: true });
  const methodToken = Object.freeze({});
  let metadataCalls = 0;
  let methodCalls = 0;
  let operationCalls = 0;
  const descriptor = createRuntimeType(
    (): RuntimeTypeMetadata => {
      metadataCalls += 1;
      return metadata("example.Value", 25n);
    },
    (): readonly object[] => {
      methodCalls += 1;
      return [methodToken];
    },
    { dynamicType },
  );
  registerRuntimeValueOperations(descriptor, () => {
    operationCalls += 1;
    return { isZero: () => true };
  });

  assert.deepEqual([metadataCalls, methodCalls, operationCalls], [0, 0, 0]);
  assert.equal(runtimeTypeOf(new DynamicValue(dynamicType)), descriptor);
  assert.deepEqual([metadataCalls, methodCalls, operationCalls], [0, 0, 0]);

  assert.equal((descriptor.String())?.text(), "example.Value");
  assert.equal((descriptor.String())?.text(), "example.Value");
  assert.equal(descriptor.$go$methods.has(methodToken), true);
  assert.equal(descriptor.$go$methods.has(methodToken), true);
  assert.equal(runtimeValueOperations(descriptor)?.isZero?.(new DynamicValue(dynamicType)), true);
  assert.equal(runtimeValueOperations(descriptor)?.isZero?.(new DynamicValue(dynamicType)), true);
  assert.deepEqual([metadataCalls, methodCalls, operationCalls], [1, 1, 1]);
});

test("repeated declarations retain only the first descriptor and its lazy operations", () => {
  const element = createRuntimeType(() => metadata("local", 25n), () => []);
  const dynamicType = Object.freeze({ comparable: true });
  const original = createRuntimeType(
    () => metadata("*local", 22n),
    () => [],
    { dynamicType, pointerElement: () => element },
  );
  const unexpected = (): never => assert.fail("duplicate declaration was retained");
  registerRuntimeValueOperations(original, () => ({ isZero: () => true }));
  const repeated = createRuntimeType(unexpected, unexpected, {
    dynamicType,
    pointerElement: unexpected,
  });
  registerRuntimeValueOperations(repeated, unexpected);
  assert.equal(repeated, original);
  assert.equal(pointerDescriptorFor(element), original);
  assert.equal(runtimeTypeOf(new DynamicValue(dynamicType)), original);
  assert.equal(repeated.String()?.text(), "*local");
  assert.equal(runtimeValueOperations(repeated)?.isZero?.(new DynamicValue(dynamicType)), true);
  const peer = createRuntimeType(() => metadata("*local", 22n), () => [], {
    dynamicType: Object.freeze({ comparable: true }),
  });
  assert.notEqual(peer, original);
});

test("lazy adapter registration survives an ESM initialization cycle", () => {
  const directory = mkdtempSync(join(tmpdir(), "gotots-reflect-cycle-"));
  const runtimeValueModule = new URL(
    "../src/internal/portable/reflect/runtime-value.js",
    import.meta.url,
  ).href;
  try {
    writeFileSync(
      join(directory, "registration-eager.mjs"),
      `import { CycleAdapter } from "./adapter-eager.mjs";
void CycleAdapter;
`,
    );
    writeFileSync(
      join(directory, "adapter-eager.mjs"),
      `import "./registration-eager.mjs";
export class CycleAdapter {}
`,
    );
    writeFileSync(
      join(directory, "entry-eager.mjs"),
      `import "./adapter-eager.mjs";
`,
    );
    const eager = spawnSync(process.execPath, [join(directory, "entry-eager.mjs")], {
      encoding: "utf8",
    });
    assert.notEqual(eager.status, 0);
    assert.match(eager.stderr, /before initialization/);

    writeFileSync(
      join(directory, "registration.mjs"),
      `import { CycleAdapter } from "./adapter.mjs";
import {
  registerRuntimeStructValueOperations,
  runtimeValueOperations,
} from ${JSON.stringify(runtimeValueModule)};

const descriptor = {};
registerRuntimeStructValueOperations(
  descriptor,
  () => CycleAdapter,
  (value) => value,
  () => [],
);

export function registeredOperations() {
  return runtimeValueOperations(descriptor);
}
`,
    );
    writeFileSync(
      join(directory, "adapter.mjs"),
      `import { registeredOperations } from "./registration.mjs";
export class CycleAdapter {
  static $is() { return true; }
}
export function operations() { return registeredOperations(); }
`,
    );
    writeFileSync(
      join(directory, "entry.mjs"),
      `import { operations } from "./adapter.mjs";
if (operations()?.numField !== 0n) {
  throw new Error("lazy reflection operations were not materialized");
}
process.stdout.write("ok\\n");
`,
    );
    const lazy = spawnSync(process.execPath, [join(directory, "entry.mjs")], {
      encoding: "utf8",
    });
    assert.equal(lazy.status, 0, lazy.stderr);
    assert.equal(lazy.stdout, "ok\n");
  } finally {
    rmSync(directory, { force: true, recursive: true });
  }
});

test("lazy pointer registration preserves the predeclared descriptor identity", () => {
  const element = createRuntimeType(
    () => metadata("int", 2n),
    () => [],
  );
  let pointerMetadataCalls = 0;
  let elementCalls = 0;
  const pointer = createRuntimeType(
    () => {
      pointerMetadataCalls += 1;
      return metadata("*int", 22n);
    },
    () => [],
    {
      pointerElement: () => {
        elementCalls += 1;
        return element;
      },
    },
  );

  assert.deepEqual([pointerMetadataCalls, elementCalls], [0, 0]);
  assert.equal(pointerDescriptorFor(element), pointer);
  assert.deepEqual([pointerMetadataCalls, elementCalls], [0, 1]);
  assert.equal(pointer.Elem(), element);
  assert.deepEqual([pointerMetadataCalls, elementCalls], [0, 2]);
});

test("typed struct registration owns common guards, locations, and copies", () => {
  type Record = {
    name: string;
    count: bigint;
    readonly secret: boolean;
    payload: GoInterfaceValue | undefined;
    child: { label: string };
  };
  const stringDescriptor = createRuntimeType(
    () => metadata("string", 24n),
    () => [],
  );
  const intDescriptor = createRuntimeType(
    () => metadata("int64", 2n),
    () => [],
  );
  const recordDescriptor = createRuntimeType(
    () => metadata("example.Record", 25n),
    () => [],
  );
  const recordAdapter = valueAdapter<Record>(Object.freeze({ comparable: true }));
  const stringAdapter = valueAdapter<string>(Object.freeze({ comparable: true }));
  const intAdapter = valueAdapter<bigint>(Object.freeze({ comparable: true }));
  const boolAdapter = valueAdapter<boolean>(Object.freeze({ comparable: true }));
  const childAdapter = valueAdapter<{ label: string }>(
    Object.freeze({ comparable: false }),
  );
  let adapterResolutionCount = 0;
  registerRuntimeStructValueOperations(
    recordDescriptor,
    (): typeof recordAdapter => {
      adapterResolutionCount += 1;
      return recordAdapter;
    },
    (record: Record): Record => record,
    (fields) => [
      fields.valueProperty(
        () => stringDescriptor,
        () => stringAdapter,
        "name",
        (record: Record): GoInterfaceValue => new stringAdapter(record.name),
      ),
      fields.valueProperty(
        () => intDescriptor,
        () => intAdapter,
        "count",
      ),
      fields.readonlyValueProperty(
        () => intDescriptor,
        () => boolAdapter,
        "secret",
      ),
      fields.interfaceValue(
        () => recordDescriptor,
        (field) => intAdapter.$is(field)
          ? field
          : GoPanic.raiseRuntime(
            "reflect: Value.Set received a value outside the interface contract",
          ),
        (record: Record): GoInterfaceValue | undefined => record.payload,
        (record: Record, field: GoInterfaceValue | undefined): void => {
          record.payload = field;
        },
      ),
      fields.copyingValueProperty(
        () => recordDescriptor,
        () => childAdapter,
        "child",
        (child): { label: string } => ({ ...child }),
      ),
    ],
    (record: Record): Record => ({ ...record }),
  );

  assert.equal(adapterResolutionCount, 0);
  const source = new recordAdapter({
    name: "before",
    count: 3n,
    secret: true,
    payload: undefined,
    child: { label: "before" },
  });
  const operations = runtimeValueOperations(recordDescriptor);
  assert.equal(adapterResolutionCount, 1);
  assert.equal(runtimeValueOperations(recordDescriptor), operations);
  assert.equal(adapterResolutionCount, 1);
  assert.equal(operations?.numField, 5n);
  const location = operations?.field?.(source, 0n);
  assert.equal(location?.type(), stringDescriptor);
  assert.equal(location?.settable, true);
  const before = location?.get();
  assert.equal(stringAdapter.$is(before), true);
  if (!stringAdapter.$is(before)) {
    throw new Error("typed string box is absent");
  }
  assert.equal(before.$go$value, "before");
  location?.set(new stringAdapter("after"));
  assert.equal(source.$go$value.name, "after");
  const address = location?.address?.();
  assert.equal(stringAdapter.$is(address), true);
  const countLocation = operations?.field?.(source, 1n);
  assert.equal(countLocation?.type(), intDescriptor);
  const count = countLocation?.get();
  assert.equal(intAdapter.$is(count), true);
  if (!intAdapter.$is(count)) {
    throw new Error("typed integer box is absent");
  }
  assert.equal(count.$go$value, 3n);
  countLocation?.set(new intAdapter(5n));
  assert.equal(source.$go$value.count, 5n);
  assert.throws(
    () => location?.set(new intAdapter(1n)),
    panicWith(/foreign interface box/),
  );
  const secretLocation = operations?.field?.(source, 2n);
  assert.equal(secretLocation?.settable, false);
  assert.throws(
    () => secretLocation?.set(new boolAdapter(false)),
    panicWith(/unaddressable value/),
  );
  const payloadLocation = operations?.field?.(source, 3n);
  payloadLocation?.set(new intAdapter(7n));
  assert.equal(intAdapter.$is(source.$go$value.payload), true);
  assert.throws(
    () => payloadLocation?.set(new stringAdapter("foreign")),
    panicWith(/outside the interface contract/),
  );
  const child = { label: "after" };
  operations?.field?.(source, 4n).set(new childAdapter(child));
  assert.notEqual(source.$go$value.child, child);
  assert.deepEqual(source.$go$value.child, child);
  const cloned = operations?.cloned?.(source);
  assert.equal(recordAdapter.$is(cloned), true);
  if (!recordAdapter.$is(cloned)) {
    throw new Error("typed record clone is absent");
  }
  assert.notEqual(cloned.$go$value, source.$go$value);
  assert.deepEqual(cloned.$go$value, source.$go$value);
  assert.throws(
    () => operations?.field?.(new DynamicValue(Object.freeze({ comparable: true })), 0n),
    panicWith(/foreign interface box/),
  );
  assert.throws(
    () => operations?.field?.(source, 5n),
    panicWith(/index out of range/),
  );
});

test("opaque struct registration preserves exact field obligations", () => {
  type Record = { hidden: string };
  const descriptor = createRuntimeType(
    () => metadata("example.Opaque", 25n),
    () => [],
  );
  const adapter = valueAdapter<Record>(Object.freeze({ comparable: true }));
  registerRuntimeOpaqueStructValueOperations(
    descriptor,
    () => adapter,
    ["reflect: field Hidden is unavailable"],
  );

  const operations = runtimeValueOperations(descriptor);
  assert.equal(operations?.numField, 1n);
  assert.throws(
    () => operations?.field?.(new adapter({ hidden: "value" }), 0n),
    panicWith(/field Hidden is unavailable/),
  );
  assert.throws(
    () => operations?.field?.(new DynamicValue(Object.freeze({ comparable: true })), 0n),
    panicWith(/foreign interface box/),
  );
});

test("indexed addresses retain distinct source locations across interface transport", () => {
  const element = createRuntimeType(() => metadata("ID", 2n), () => []);
  const scalar = valueAdapter<bigint>(Object.freeze({ comparable: true }));
  const address = valueAdapter<number>(Object.freeze({ comparable: true }));
  const values = [11n, 12n];
  registerRuntimeValueOperations(element, () => ({
    int: box => {
      assert.ok(scalar.$is(box));
      return box.$go$value;
    },
    boxInt: value => new scalar(value),
  }));
  function indexed(kind: bigint) {
    const token = Object.freeze({ comparable: false });
    const descriptor = createRuntimeType(
      () => metadata(kind === 17n ? "[2]ID" : "[]ID", kind),
      () => [],
      { dynamicType: token },
    );
    registerRuntimeValueOperations(descriptor, () => ({
      len: () => 2n,
      index: (_box, index) => {
        const slot = Number(index);
        return {
          type: () => element,
          settable: true,
          get: () => {
            const value = values[slot];
            assert.ok(value !== undefined);
            return new scalar(value);
          },
          set: box => {
            assert.ok(scalar.$is(box));
            values[slot] = box.$go$value;
          },
          address: () => new address(slot),
        };
      },
    }));
    return ValueOf(new DynamicValue(token));
  }
  const array = indexed(17n);
  assert.equal(array.Index(0n).CanAddr(), false);
  assert.equal(array.Index(0n).CanSet(), false);
  assert.throws(() => array.Index(0n).SetInt(9n), GoPanic);
  assert.throws(() => array.Index(-1n), GoPanic);
  assert.throws(() => array.Index(2n), GoPanic);

  const slice = indexed(23n);
  const first = slice.Index(0n).Addr();
  const second = slice.Index(1n).Addr();
  const recovered = ValueOf(first.Interface());
  assert.equal(first.Type(), second.Type());
  assert.equal(recovered.Type(), first.Type());
  assert.equal(recovered.IsNil(), false);
  recovered.Elem().SetInt(21n);
  second.Elem().SetInt(22n);
  assert.equal(first.Elem().Int(), 21n);
  assert.deepEqual(values, [21n, 22n]);
  assert.throws(() => ValueOf(new address(0)).Elem(), GoPanic);
});

test("typed pointer registration preserves nil and aliased element storage", () => {
  type Record = { count: bigint };
  type Cell = { value: Record };
  const recordDescriptor = createRuntimeType(
    () => metadata("example.Record", 25n),
    () => [],
  );
  const pointerDescriptor = createRuntimeType(
    () => metadata("*example.Record", 22n),
    () => [],
  );
  const recordAdapter = valueAdapter<Record>(Object.freeze({ comparable: true }));
  const pointerAdapter = valueAdapter<Cell | undefined>(
    Object.freeze({ comparable: true }),
  );
  registerRuntimePointerValueOperations(
    pointerDescriptor,
    () => pointerAdapter,
    (elements) => ({
      element: elements.value(
        () => recordDescriptor,
        () => recordAdapter,
        (cell: Cell): Record => cell.value,
        (cell: Cell, value: Record): void => {
          cell.value = value;
        },
      ),
      newPointer: (): Cell => ({ value: { count: 0n } }),
    }),
  );

  const operations = runtimeValueOperations(pointerDescriptor);
  const cell: Cell = { value: { count: 4n } };
  const pointer = new pointerAdapter(cell);
  assert.equal(operations?.isNil?.(pointer), false);
  assert.equal(operations?.isNil?.(new pointerAdapter(undefined)), true);
  const location = operations?.elem?.(pointer);
  assert.equal(location?.type(), recordDescriptor);
  location?.set(new recordAdapter({ count: 9n }));
  assert.equal(cell.value.count, 9n);
  assert.equal(operations?.elem?.(new pointerAdapter(undefined)), undefined);
  const zero = operations?.zero?.();
  assert.equal(pointerAdapter.$is(zero), true);
  if (!pointerAdapter.$is(zero)) {
    throw new Error("typed pointer zero is absent");
  }
  assert.equal(zero.$go$value, undefined);
  const fresh = operations?.newPointer?.();
  assert.equal(pointerAdapter.$is(fresh), true);
  if (!pointerAdapter.$is(fresh) || fresh.$go$value === undefined) {
    throw new Error("typed pointer allocation is absent");
  }
  assert.equal(fresh.$go$value.value.count, 0n);
});

function metadata(text: string, kind: bigint): RuntimeTypeMetadata {
  return {
    identity: text,
    kind,
    text,
    size: 8n,
    align: 8n,
  };
}

function valueAdapter<T>(
  dynamicType: { readonly comparable: boolean },
): RuntimeValueAdapter<T> {
  return class Adapter extends GoInterfaceValue {
    readonly $go$type = dynamicType;
    readonly $go$methods: ReadonlySet<object> = new Set();
    readonly $go$formatString = false;

    constructor(readonly $go$value: T) {
      super();
    }

    static $is(value: GoInterfaceValue | undefined): value is Adapter {
      return value !== undefined && value.$go$type === dynamicType;
    }

    $go$implements(contract: readonly object[]): boolean {
      return contract.length === 0;
    }

    $go$equal(other: GoInterfaceValue): boolean {
      return Adapter.$is(other) && other.$go$value === this.$go$value;
    }

    $go$hash(): number {
      return 0;
    }

    $go$format(): string {
      return "adapter value";
    }
  };
}

function panicWith(pattern: RegExp): (failure: object) => boolean {
  return (failure: object): boolean => failure instanceof GoPanic
    && pattern.test(failure.value.$go$format("v", "", undefined));
}
