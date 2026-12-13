import assert from "node:assert/strict";
import test from "node:test";

import { GoMap, type GoMapValue } from "@gotots/runtime/map.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";

import { Seq } from "../src/iter.js";
import { sliceValues } from "../src/internal/runtime/slice.js";
import {
  MapsCopyKernel as Copy,
  MapsEqualFuncKernel as MapsEqualFunc,
  MapsKeysKernel as Keys,
  MapsValuesKernel as MapValues,
} from "../src/internal/facets/generic-maps-kernel.js";
import {
  SlicesAppendSeqKernel as AppendSeq,
  SlicesBinarySearchFuncKernel as BinarySearchFunc,
  SlicesBinarySearchKernel as BinarySearch,
  SlicesClipKernel as Clip,
  SlicesCloneKernel as Clone,
  SlicesCollectKernel as Collect,
  SlicesCompactFuncKernel as CompactFunc,
  SlicesCompactKernel as Compact,
  SlicesCompareFuncKernel as CompareFunc,
  SlicesCompareKernel as Compare,
  SlicesConcatKernel as Concat,
  SlicesContainsFuncKernel as ContainsFunc,
  SlicesContainsKernel as Contains,
  SlicesDeleteFuncKernel as DeleteFunc,
  SlicesDeleteKernel as Delete,
  SlicesEqualFuncKernel as EqualFunc,
  SlicesEqualKernel as Equal,
  SlicesIndexFuncKernel as IndexFunc,
  SlicesIndexKernel as Index,
  SlicesInsertKernel as Insert,
  SlicesRepeatKernel as Repeat,
  SlicesReplaceKernel as Replace,
  SlicesReverseKernel as Reverse,
  SlicesSortFuncKernel as SortFunc,
  SlicesSortKernel as Sort,
  SlicesSortStableFuncKernel as SortStableFunc,
  SlicesSortedFuncKernel as SortedFunc,
  SlicesSortedKernel as Sorted,
  SlicesBackwardKernel as Backward,
  SlicesMaxKernel as Max,
  SlicesMinKernel as Min,
  SlicesValuesKernel as Values,
} from "../src/internal/facets/generic-slices-kernel.js";

function values<T>(source: RuntimeSlice<T>): T[] {
  return sliceValues(source);
}

const copyValue = <T>(value: T): T => value;
const copyNumber = (value: number): number => value;
const copyString = (value: string): string => value;
const equalValue = <T>(left: T, right: T): boolean => left === right;
const lessValue = <T extends number | string>(left: T, right: T): boolean => (
  left < right
);
const sliceValue = <T>(source: RuntimeSlice<T>): RuntimeSlice<T> => source;
const zeroNumber = (): number => 0;
const zeroString = (): string => "";

test("slices extrema use the selected operation for signed zero and NaN", () => {
  const maximum = (...numbers: number[]) => Max(Math.max, sliceValue, copyNumber, copyNumber, RuntimeSlice.literal(numbers));
  const minimum = (...numbers: number[]) => Min(Math.min, sliceValue, copyNumber, copyNumber, RuntimeSlice.literal(numbers));
  assert.equal(maximum(-0, 0), 0);
  assert.equal(minimum(0, -0), -0);
  assert.equal(maximum(10, NaN), NaN);
  assert.equal(minimum(NaN, 1), NaN);
  assert.throws(() => maximum());
  assert.throws(() => minimum());
});

test("slices.Backward reads each reached element at its original reverse index", () => {
  const source = RuntimeSlice.literal([1, 2, 3]);
  const reads: number[] = [];
  const sequence = Backward<RuntimeSlice<number>, number, number>(
    sliceValue,
    copyNumber,
    value => { reads.push(value); return value; },
    source,
  );
  const visited: [bigint, number][] = [];
  sequence.value?.((index, value) => {
    visited.push([index, value]);
    source.set(1, 42);
    return index !== 1n;
  });
  assert.deepEqual(visited, [[2n, 3], [1n, 42]]);
  assert.deepEqual(reads, [3, 42]);
  Backward(sliceValue, copyNumber, copyNumber, RuntimeSlice.nil<number>()).value?.(undefined);
});

test("slices search and comparison operations are generic", (): void => {
  const source = RuntimeSlice.literal([1, 3, 3, 8]);
  assert.deepEqual(BinarySearch(
    lessValue,
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    source,
    3,
  ), [1n, true]);
  assert.deepEqual(BinarySearch(
    lessValue,
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    source,
    4,
  ), [3n, false]);
  assert.deepEqual(BinarySearchFunc<RuntimeSlice<number>, number, number, string>(
    sliceValue,
    copyNumber,
    copyNumber,
    source,
    "3",
    (value: number, target: string): bigint => BigInt(value - Number(target)),
  ), [1n, true]);
  assert.equal(Contains(
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    source,
    8,
  ), true);
  assert.equal(ContainsFunc(
    sliceValue,
    copyValue,
    copyValue,
    source,
    (value: number): boolean => value > 5,
  ), true);
  assert.equal(Index(
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    source,
    3,
  ), 1n);
  assert.equal(IndexFunc(
    sliceValue,
    copyValue,
    copyValue,
    source,
    (value: number): boolean => value % 2 === 0,
  ), 3n);
  assert.equal(Equal(
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    source,
    RuntimeSlice.literal([1, 3, 3, 8]),
  ), true);
  assert.equal(EqualFunc(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    copyValue,
    source,
    RuntimeSlice.literal(["1", "3", "3", "8"]),
    (left: number, right: string): boolean => String(left) === right,
  ), true);
  assert.equal(Compare<RuntimeSlice<string>, string, string>(
    lessValue,
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    RuntimeSlice.literal(["a", "b"]),
    RuntimeSlice.literal(["a", "c"]),
  ), -1n);
  assert.equal(CompareFunc<
    RuntimeSlice<number>,
    RuntimeSlice<number>,
    number,
    number,
    number,
    number
  >(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    copyNumber,
    source,
    RuntimeSlice.literal([1, 3, 4]),
    (left: number, right: number): bigint => BigInt(left - right),
  ), -1n);
});

test("slices transformations preserve order and nilness", (): void => {
  const source = RuntimeSlice.literal([1, 1, 2, 2, 3]);
  assert.deepEqual(values(Compact(
    sliceValue,
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    copyValue,
    zeroNumber,
    source,
  )), [1, 2, 3]);
  assert.deepEqual(values(source), [1, 2, 3, 0, 0]);
  assert.deepEqual(values(CompactFunc(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    zeroString,
    RuntimeSlice.literal(["A", "a", "B"]),
    (left, right): boolean => left.toLowerCase() === right.toLowerCase(),
  )), ["A", "B"]);
  assert.deepEqual(values(Delete(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    zeroNumber,
    RuntimeSlice.literal([0, 1, 2, 3]),
    1n,
    3n,
  )), [0, 3]);
  assert.deepEqual(values(DeleteFunc(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    zeroNumber,
    RuntimeSlice.literal([1, 2, 3, 4]),
    (value): boolean => value % 2 === 0,
  )), [1, 3]);
  assert.deepEqual(values(Insert(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    zeroNumber,
    RuntimeSlice.literal([1, 4]),
    1n,
    RuntimeSlice.literal([2, 3]),
  )), [1, 2, 3, 4]);
  assert.deepEqual(values(Repeat(
    sliceValue,
    sliceValue,
    copyString,
    copyString,
    copyString,
    RuntimeSlice.literal(["x", "y"]),
    3n,
  )), ["x", "y", "x", "y", "x", "y"]);
  assert.deepEqual(values(Replace(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    zeroNumber,
    RuntimeSlice.literal([1, 2, 3, 4]),
    1n,
    3n,
    RuntimeSlice.literal([8, 9]),
  )), [1, 8, 9, 4]);
  assert.equal(Clone(
    sliceValue,
    sliceValue,
    copyNumber,
    copyNumber,
    copyNumber,
    RuntimeSlice.nil<number>(),
  ).isNil(), true);
  assert.equal(Clip(RuntimeSlice.literal([1, 2])).capacity, 2);
});

test("slices sequence and sorting operations use one typed path", (): void => {
  const sequence = new Seq<number>((yieldValue): void => {
    yieldValue?.(3);
    yieldValue?.(1);
    yieldValue?.(2);
  });
  assert.deepEqual(
    values(Collect(copyValue, copyValue, sequence)),
    [3, 1, 2],
  );
  assert.deepEqual(values(AppendSeq(
    sliceValue,
    sliceValue,
    copyNumber,
    copyNumber,
    copyNumber,
    zeroNumber,
    RuntimeSlice.literal([0]),
    sequence,
  )), [0, 3, 1, 2]);
  assert.deepEqual(values(Concat(
    sliceValue,
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    zeroNumber,
    RuntimeSlice.literal([
      RuntimeSlice.literal([1, 2]),
      RuntimeSlice.literal([3]),
    ]),
  )), [1, 2, 3]);

  const ordered = RuntimeSlice.literal([3, Number.NaN, 1, 2]);
  Sort<RuntimeSlice<number>, number, number>(
    lessValue,
    sliceValue,
    copyValue,
    equalValue,
    copyValue,
    copyValue,
    ordered,
  );
  assert.equal(Number.isNaN(ordered.get(0)), true);
  assert.deepEqual(sliceValues(ordered).slice(1), [1, 2, 3]);

  const descending = RuntimeSlice.literal([1, 3, 2]);
  SortFunc<RuntimeSlice<number>, number, number>(
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    descending,
    (left: number, right: number): bigint => BigInt(right - left),
  );
  assert.deepEqual(values(descending), [3, 2, 1]);

  const stableValues = RuntimeSlice.literal([4, 1, 3, 1, 2]);
  SortStableFunc(
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    stableValues,
    (left: number, right: number): bigint => BigInt(left - right),
  );
  assert.deepEqual(values(stableValues), [1, 1, 2, 3, 4]);

  let canonicalPanic = "";
  try {
    SortFunc<RuntimeSlice<number>, number, number>(
      sliceValue,
      copyValue,
      copyValue,
      copyValue,
      RuntimeSlice.literal([2, 1]),
      undefined,
    );
  } catch (failure: unknown) {
    canonicalPanic = String(failure);
  }
  assert.notEqual(canonicalPanic, "");

  const sortedValues = RuntimeSlice.literal([6, 1, 5, 2, 4, 3]);
  let comparisonCount = 0;
  SortFunc<RuntimeSlice<number>, number, number>(
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    sortedValues,
    (left: number, right: number): bigint => {
      comparisonCount += 1;
      return BigInt(left - right);
    },
  );
  assert.deepEqual(values(sortedValues), [1, 2, 3, 4, 5, 6]);
  assert.ok(comparisonCount <= 18);

  const empty = RuntimeSlice.literal<number>([]);
  SortFunc<RuntimeSlice<number>, number, number>(
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    empty,
    undefined,
  );
  assert.deepEqual(values(empty), []);

  const stable = RuntimeSlice.literal([
    { key: 1, order: "a" },
    { key: 0, order: "b" },
    { key: 1, order: "c" },
  ]);
  SortStableFunc<
    RuntimeSlice<{ key: number; order: string }>,
    { key: number; order: string },
    { key: number; order: string }
  >(
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    stable,
    (left, right): bigint => BigInt(left.key - right.key),
  );
  assert.deepEqual(values(stable).map((entry): string => entry.order), ["b", "a", "c"]);
  assert.deepEqual(values(Sorted<number, number>(
    lessValue,
    copyValue,
    equalValue,
    copyValue,
    copyValue,
    sequence,
  )), [1, 2, 3]);
  assert.deepEqual(values(SortedFunc<number, number>(
    copyValue,
    copyValue,
    copyValue,
    sequence,
    (left: number, right: number): bigint => BigInt(right - left),
  )), [3, 2, 1]);

  const yielded: number[] = [];
  Values<RuntimeSlice<number>, number, number>(
    sliceValue,
    copyValue,
    copyValue,
    RuntimeSlice.literal([4, 5]),
  ).value?.((value): boolean => {
    yielded.push(value);
    return true;
  });
  assert.deepEqual(yielded, [4, 5]);
  const reversed = RuntimeSlice.literal([1, 2, 3]);
  Reverse(sliceValue, copyNumber, copyNumber, copyNumber, reversed);
  assert.deepEqual(values(reversed), [3, 2, 1]);
});

test("maps functions use the semantic GoMapValue contract", (): void => {
  const mapValue = <K, V>(value: GoMapValue<K, V>): GoMapValue<K, V> => value;
  const first = GoMap.make<string, number>(0, 0, [["a", 1], ["b", 2]]);
  const second = GoMap.make<string, number>(0, 0, [["a", 1], ["b", 2]]);
  assert.equal(
    MapsEqualFunc(
      mapValue,
      mapValue,
      copyValue,
      copyValue,
      first,
      second,
      (left, right): boolean => left === right,
    ),
    true,
  );
  const target = GoMap.make<string, number>(0, 0, []);
  Copy(mapValue, mapValue, copyValue, copyValue, target, first);
  assert.deepEqual(target.keys().sort(), ["a", "b"]);

  const keys: string[] = [];
  Keys(mapValue, copyValue, first).value?.((key): boolean => {
    keys.push(key);
    return true;
  });
  assert.deepEqual(keys.sort(), ["a", "b"]);

  const mapValues: number[] = [];
  MapValues(mapValue, copyValue, first).value?.((value): boolean => {
    mapValues.push(value);
    return true;
  });
  assert.deepEqual(mapValues.sort(), [1, 2]);
});

test("callback collection facets have one typed internal owner", (): void => {
  assert.equal(
    ContainsFunc(
      sliceValue,
      copyValue,
      copyValue,
      RuntimeSlice.literal([1, 2, 3]),
      (value): boolean => value === 2,
    ),
    true,
  );
  const sortable = RuntimeSlice.literal([
    { group: 1, order: "a" },
    { group: 0, order: "b" },
    { group: 1, order: "c" },
  ]);
  SortStableFunc<
    RuntimeSlice<{ group: number; order: string }>,
    { group: number; order: string },
    { group: number; order: string }
  >(
    sliceValue,
    copyValue,
    copyValue,
    copyValue,
    sortable,
    (left, right): bigint => BigInt(left.group - right.group),
  );
  assert.deepEqual(
    sliceValues(sortable).map((entry): string => entry.order),
    ["b", "a", "c"],
  );

  const source = GoMap.make<string, number>(0, 0, [["a", 1], ["b", 2]]);
  const keys: string[] = [];
  Keys(
    (value): GoMapValue<string, number> => value,
    (key): string => key,
    source,
  ).value?.((key): boolean => {
    keys.push(key);
    return true;
  });
  assert.deepEqual(keys.sort(), ["a", "b"]);
});
