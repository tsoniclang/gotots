import { GoString } from "@gotots/runtime/string-value.js";
import type { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import assert from "node:assert/strict";
import test from "node:test";
import { GoPanic } from "@gotots/runtime/panic.js";
import { ProviderInterfaceValue } from "../src/internal/portable/io/value.js";
import {
  ProviderError,
  isGoError,
} from "../src/internal/runtime/error.js";
import {
  Cond,
  type Locker,
  Map as SyncMap,
  Mutex,
  NewCond,
  Once,
  OnceFunc,
  OnceValue,
  OnceValues,
  Pool,
  RWMutex,
  WaitGroup,
} from "../src/sync.js";

const testLockerType = Object.freeze({ comparable: true });

class TestLocker extends ProviderInterfaceValue implements Locker {
  readonly #mutex = new Mutex();

  constructor() {
    super(testLockerType);
  }

  Lock(): void {
    Mutex.Lock(this.#mutex);
  }

  Unlock(): void {
    Mutex.Unlock(this.#mutex);
  }
}

test("Mutex rejects serial blocking and unmatched unlock", () => {
  const mutex = new Mutex();
  Mutex.Lock(mutex);
  assert.throws(
    () => Mutex.Lock(mutex),
    panicWith(/would block under serial execution/u),
  );
  Mutex.Unlock(mutex);
  Mutex.Lock(mutex);
  Mutex.Unlock(mutex);
  assert.throws(() => Mutex.Unlock(mutex), panicWith(/unlocked mutex/u));
});

test("Cond rejects a wait that would block", () => {
  const locker = new TestLocker();
  const condition = NewCond(locker);
  locker.Lock();
  assert.throws(
    () => Cond.Wait(condition),
    panicWith(/would block under serial execution/u),
  );
  Cond.Signal(condition);
  Cond.Broadcast(condition);
  locker.Unlock();
});

test("RWMutex allows readers and rejects a serially blocked writer", () => {
  const mutex = new RWMutex();
  RWMutex.RLock(mutex);
  RWMutex.RLock(mutex);
  assert.throws(
    () => RWMutex.Lock(mutex),
    panicWith(/would block under serial execution/u),
  );
  RWMutex.RUnlock(mutex);
  RWMutex.RUnlock(mutex);
  RWMutex.Lock(mutex);
  RWMutex.Unlock(mutex);
});

test("Once, OnceFunc, and OnceValue evaluate exactly once", () => {
  const once = new Once();
  let count = 0;
  Once.Do(once, () => {
    count += 1;
  });
  Once.Do(once, () => {
    count += 1;
  });

  const onceFunction = OnceFunc(() => {
    count += 10;
  });
  onceFunction();
  onceFunction();

  const onceValue = OnceValue(() => {
    count += 100;
    return count;
  });
  assert.deepEqual([onceValue(), onceValue()], [111, 111]);
  assert.equal(count, 111);
});

test("OnceValues shares the evaluation and panic but not the returned pair", () => {
  let calls = 0;
  const pair = OnceValues((): [number, boolean] => [++calls, false]);
  assert.equal(calls, 0);
  pair()[1] = true;
  assert.deepEqual(pair(), [1, false]);
  const failure = new Error("paired");
  const broken = OnceValues(() => {
    calls += 1;
    throw failure;
  });
  assert.throws(broken, (cause) => cause === failure);
  assert.throws(broken, (cause) => cause === failure);
  assert.equal(calls, 2);
});

test("OnceValue replays the first panic", () => {
  let count = 0;
  const onceValue = OnceValue<number>(() => {
    count += 1;
    GoPanic.raise(new ProviderError(GoString.fromText("once failure")));
  });

  let first: object | undefined;
  let second: object | undefined;
  try {
    onceValue();
  } catch (failure) {
    first = failure as object;
  }
  try {
    onceValue();
  } catch (failure) {
    second = failure as object;
  }
  assert.equal(first, second);
  assert.equal(count, 1);
});

test("WaitGroup completes inline work and rejects a blocking wait", () => {
  const group = new WaitGroup();
  WaitGroup.Add(group, 1n);
  assert.throws(
    () => WaitGroup.Wait(group),
    panicWith(/would block under serial execution/u),
  );
  WaitGroup.Done(group);
  WaitGroup.Go(group, () => undefined);
  WaitGroup.Wait(group);
  assert.throws(
    () => WaitGroup.Done(group),
    panicWith(/negative WaitGroup counter/u),
  );
});

test("WaitGroup propagates an inline task failure", () => {
  const group = new WaitGroup();
  const failure = new Error("worker failure");
  assert.throws(
    () => WaitGroup.Go(group, () => {
      throw failure;
    }),
    (caught: unknown): boolean => caught === failure,
  );
  WaitGroup.Wait(group);
});

test("sync Map and Pool preserve stored interface values", () => {
  const key = new ProviderError(GoString.fromText("key"));
  const first = new ProviderError(GoString.fromText("first"));
  const second = new ProviderError(GoString.fromText("second"));
  const values = new SyncMap();

  assert.deepEqual(SyncMap.Load(values, key), [undefined, false]);
  SyncMap.Store(values, key, first);
  assert.deepEqual(SyncMap.LoadOrStore(values, key, second), [first, true]);

  const visited: Array<[object | undefined, object | undefined]> = [];
  SyncMap.Range(values, (entryKey, entryValue) => {
    visited.push([entryKey, entryValue]);
    return true;
  });
  assert.deepEqual(visited, [[key, first]]);
  assert.deepEqual(SyncMap.LoadAndDelete(values, key), [first, true]);
  assert.deepEqual(SyncMap.LoadAndDelete(values, key), [undefined, false]);
  SyncMap.Store(values, key, undefined);
  assert.deepEqual(SyncMap.LoadAndDelete(values, key), [undefined, true]);
  SyncMap.Store(values, key, first);
  SyncMap.Delete(values, key);
  assert.deepEqual(SyncMap.Load(values, key), [undefined, false]);
  SyncMap.Store(values, key, second);
  SyncMap.Clear(values);
  assert.deepEqual(SyncMap.Load(values, key), [undefined, false]);

  const pool = new Pool(() => second);
  Pool.Put(pool, first);
  assert.equal(Pool.Get(pool), first);
  assert.equal(Pool.Get(pool), second);
});

class MapKey extends ProviderInterfaceValue {
  static readonly comparable = true;
  comparisons = 0;

  constructor(readonly id: number) {
    super(MapKey);
  }

  override $go$hash(): number {
    return this.id & 1023;
  }

  override $go$equal(other: GoInterfaceValue): boolean {
    this.comparisons++;
    return other instanceof MapKey && this.id === other.id;
  }
}

class UnhashableKey extends ProviderInterfaceValue {
  constructor() {
    super({ comparable: false });
  }

  override $go$hash(): never {
    return GoPanic.raiseRuntime("runtime error: hash of unhashable dynamic interface value");
  }
}

test("sync Map.Range invokes a nil callback only for a present entry", () => {
  const values = new SyncMap();
  SyncMap.Range(values, undefined);
  SyncMap.Store(values, undefined, undefined);
  assert.throws(() => SyncMap.Range(values, undefined), panicWith(/nil function/));
  SyncMap.Clear(values);
  SyncMap.Range(values, undefined);
});

test("sync Map compares only candidates with the requested Go hash", () => {
  const values = new SyncMap();
  const keys = Array.from({ length: 1024 }, (_, index) => new MapKey(index));
  for (const key of keys) SyncMap.Store(values, key, key);
  assert.equal(keys.reduce((sum, key) => sum + key.comparisons, 0), 0);
  for (const key of keys) {
    const [found, present] = SyncMap.Load(values, new MapKey(key.id));
    assert.equal(present, true);
    assert.equal(found === key, true);
    assert.equal(SyncMap.LoadOrStore(values, new MapKey(key.id), undefined)[0] === key, true);
    assert.equal(SyncMap.LoadAndDelete(values, new MapKey(key.id))[0] === key, true);
  }
  assert.equal(keys.reduce((sum, key) => sum + key.comparisons, 0), 3 * keys.length);
});

test("sync Map distinguishes colliding boxed keys, nil keys and stored nil values", () => {
  const values = new SyncMap();
  const first = new MapKey(0);
  const second = new MapKey(1024);
  const third = new MapKey(2048);
  SyncMap.Store(values, undefined, undefined);
  SyncMap.Store(values, first, second);
  assert.deepEqual(SyncMap.LoadOrStore(values, second, undefined), [undefined, false]);
  SyncMap.Store(values, third, first);
  SyncMap.Store(values, new MapKey(0), third);
  assert.equal(SyncMap.Load(values, first)[0] === third, true);
  assert.deepEqual(SyncMap.LoadAndDelete(values, new MapKey(1024)), [undefined, true]);
  assert.deepEqual(SyncMap.Load(values, second), [undefined, false]);
  assert.deepEqual(SyncMap.LoadAndDelete(values, undefined), [undefined, true]);
  assert.equal(SyncMap.Load(values, third)[0] === first, true);
  const seen = new Set<number>();
  SyncMap.Range(values, (key) => {
    assert.ok(key instanceof MapKey);
    assert.equal(seen.has(key.id), false);
    seen.add(key.id);
    SyncMap.Delete(values, key);
    return true;
  });
  assert.deepEqual(seen, new Set([0, 2048]));
  SyncMap.Range(values, () => assert.fail("deleted entry survived range"));
  SyncMap.Store(values, first, second);
  SyncMap.Store(values, second, first);
  let visits = 0;
  SyncMap.Range(values, () => {
    visits++;
    return false;
  });
  assert.equal(visits, 1);
  SyncMap.Clear(values);
  assert.deepEqual(SyncMap.Load(values, second), [undefined, false]);
});

test("sync Map rejects unhashable keys even on an empty map", () => {
  const values = new SyncMap();
  const key = new UnhashableKey();
  const unhashable = panicWith(/hash of unhashable/);
  assert.throws(() => SyncMap.Load(values, key), unhashable);
  assert.throws(() => SyncMap.Store(values, key, undefined), unhashable);
  assert.throws(() => SyncMap.LoadOrStore(values, key, undefined), unhashable);
  assert.throws(() => SyncMap.Delete(values, key), unhashable);
  assert.throws(() => SyncMap.LoadAndDelete(values, key), unhashable);
  SyncMap.Range(values, () => assert.fail("failed insertion published an entry"));
});

function panicWith(pattern: RegExp): (failure: object) => boolean {
  return (failure: object): boolean => failure instanceof GoPanic
    && isGoError(failure.value)
    && pattern.test(failure.value.Error().text());
}
