import { RuntimeSlice } from "@gotots/runtime/slice.js";
import { GoString } from "@gotots/runtime/string-value.js";
import type { gostring, int } from "@gotots/gostdlib/internal/scalars.js";

import { hostInteger } from "../../host-integer.js";

import { sliceValues } from "../../runtime/slice.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import { Seq } from "../../../iter.js";
import { decodeRuneAt, runeBoundaries } from "../utf8/codec.js";
import { findPattern } from "./byte-search.js";

export function Join(values: RuntimeSlice<gostring>, separator: gostring): gostring {
  const count = values.sourceLength();
  if (count === 0 || count === 0n) return GoString.empty;
  if (count === 1 || count === 1n) return values.get(0);
  return GoString.fromText(sliceValues(values).map((value) => value.text()).join(separator.text()));
}

export function Split(text: gostring, separator: gostring): RuntimeSlice<gostring> {
  return SplitN(text, separator, -1n);
}

export function SplitSeq(text: gostring, separator: gostring): Seq<gostring> {
  const delimiter = separator.text();
  let start = 0;
  return new Seq<gostring>((yieldValue): void => {
    if (delimiter.length === 0) {
      while (start < Number(text.sourceLength())) {
        const [, width] = decodeRuneAt(text, start);
        const end = start + hostInteger(width);
        if (yieldValue === undefined) GoPanic.raiseRuntime("call of nil yield function");
        if (!yieldValue(text.slice(start, end))) return;
        start = end;
      }
      return;
    }
    if (yieldValue === undefined) GoPanic.raiseRuntime("call of nil yield function");
    for (;;) {
      const end = findPattern(text, delimiter, start);
      if (end < 0) {
        yieldValue(text.slice(start));
        return;
      }
      if (!yieldValue(text.slice(start, end))) return;
      start = end + delimiter.length;
    }
  });
}

export function SplitN(
  text: gostring,
  separator: gostring,
  count: int,
): RuntimeSlice<gostring> {
  if (count === 0n) {
    return RuntimeSlice.nil<gostring>();
  }
  const separatorText = separator.text();
  if (separatorText.length === 0) {
    const boundaries = runeBoundaries(text);
    const runeCount = boundaries.length - 1;
    const hostCount = hostInteger(count);
    const partCount = count < 0n || hostCount > runeCount ? runeCount : hostCount;
    const parts: gostring[] = [];
    for (let index = 0; index < partCount; index += 1) {
      const start = boundaries[index];
      const end = index + 1 === partCount
        ? Number(text.sourceLength())
        : boundaries[index + 1];
      if (start === undefined || end === undefined) throw new RangeError("Missing rune boundary.");
      parts.push(text.slice(start, end));
    }
    return RuntimeSlice.literal(parts);
  }
  const parts: gostring[] = [];
  let start = 0;
  const hostCount = count < 0n ? Number.POSITIVE_INFINITY : hostInteger(count);
  for (let index = 1; index < hostCount; index += 1) {
    const separatorIndex = findPattern(text, separatorText, start);
    if (separatorIndex < 0) {
      break;
    }
    parts.push(text.slice(start, separatorIndex));
    start = separatorIndex + separatorText.length;
  }
  parts.push(text.slice(start));
  return RuntimeSlice.literal(parts);
}
