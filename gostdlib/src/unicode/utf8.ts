import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { bool, gostring, int, int32, uint8 } from "@gotots/gostdlib/internal/scalars.js";
import {
  hostInteger,
  integerFromHost,
} from "../internal/host-integer.js";

import {
  type ByteSource,
  runeCount,
  decodeLastRune,
  decodeRuneAt,
  encodeRune,
  RuneError as runeError,
  RuneSelf as runeSelf,
} from "../internal/portable/utf8/codec.js";

export const RuneError: int32 = runeError;
export const RuneSelf: int32 = runeSelf;
export const UTFMax: int = 4n;

export { validRune as ValidRune } from "../internal/portable/utf8/codec.js";

export function AppendRune(target: RuntimeSlice<uint8>, rune: int32): RuntimeSlice<uint8> {
  return target.append(0, encodedBytes(rune));
}

export function DecodeRune(source: RuntimeSlice<uint8>): [int32, int] {
  return decodeRuneAt(sliceBytes(source), 0);
}

export function DecodeRuneInString(value: gostring): [int32, int] {
  return decodeRuneAt(value, 0);
}

export function DecodeLastRuneInString(value: gostring): [int32, int] {
  return decodeLastRune(value);
}

export function EncodeRune(target: RuntimeSlice<uint8>, rune: int32): int {
  const bytes = encodedBytes(rune);
  for (let index = 0; index < bytes.length; index += 1) {
    target.set(index, bytes[index]!);
  }
  return integerFromHost(bytes.length);
}

export function FullRune(source: RuntimeSlice<uint8>): bool {
  return fullRunePrefix(
    source.length,
    source.length > 0 ? source.get(0) : 0,
    source.length > 1 ? source.get(1) : 0,
    source.length > 2 ? source.get(2) : 0,
  );
}

export function FullRuneInString(source: gostring): bool {
  const length = Number(source.sourceLength());
  return fullRunePrefix(
    length,
    length > 0 ? source.read(0) : 0,
    length > 1 ? source.read(1) : 0,
    length > 2 ? source.read(2) : 0,
  );
}

export function RuneCount(source: RuntimeSlice<uint8>): int {
  return integerFromHost(runeCount(sliceBytes(source)));
}

export function RuneCountInString(source: gostring): int {
  return integerFromHost(runeCount(source));
}

export function RuneStart(value: uint8): bool {
  return (value & 0xc0) !== 0x80;
}

export function ValidString(value: gostring): bool {
  return validBytes(value);
}

export function Valid(source: RuntimeSlice<uint8>): bool {
  return validBytes(sliceBytes(source));
}

function validBytes(value: ByteSource): bool {
  for (let index = 0; index < Number(value.sourceLength()); ) {
    const [rune, width] = decodeRuneAt(value, index);
    if (rune === RuneError && width === 1n) {
      return false;
    }
    index += hostInteger(width);
  }
  return true;
}

function sliceBytes(source: RuntimeSlice<uint8>): ByteSource {
  return { sourceLength: () => source.length, read: (index) => source.get(index) };
}

function fullRunePrefix(
  length: number,
  first: number,
  second: number,
  third: number,
): bool {
  if (length === 0) {
    return false;
  }
  if (first < 0xc2 || first > 0xf4) {
    return true;
  }
  const width = first < 0xe0 ? 2 : first < 0xf0 ? 3 : 4;
  if (length >= width) {
    return true;
  }
  if (length > 1 && !validSecondByte(first, second)) {
    return true;
  }
  return length > 2 && (third < 0x80 || third > 0xbf);
}

function validSecondByte(first: number, second: number): bool {
  return second >= (first === 0xe0 ? 0xa0 : first === 0xf0 ? 0x90 : 0x80)
    && second <= (first === 0xed ? 0x9f : first === 0xf4 ? 0x8f : 0xbf);
}

function encodedBytes(rune: int32): uint8[] {
  return [...encodeRune(rune)].map((value) => value.charCodeAt(0));
}
