import { GoString } from "@gotots/runtime/string-value.js";
import type { GoError } from "@gotots/runtime/interface-value.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { gostring, int, uint8 } from "@gotots/gostdlib/internal/scalars.js";

import { encodeRune } from "../utf8/codec.js";
import { IsPrint } from "../unicode/properties.js";
import { ProviderError } from "../../runtime/error.js";

const digits = "0123456789abcdef";
const errLength = ProviderError.fromText("encoding/hex: odd length hex string");

export function EncodedLen(length: int): int {
  return length * 2n;
}

export function AppendEncode(
  destination: RuntimeSlice<uint8>,
  source: RuntimeSlice<uint8>,
): RuntimeSlice<uint8> {
  const encoded: uint8[] = [];
  for (let index = 0; index < source.length; index += 1) {
    const value = source.get(index);
    encoded.push(
      digits.charCodeAt(Math.floor(value / 16)),
      digits.charCodeAt(value % 16),
    );
  }
  return destination.append(0, encoded);
}

export function AppendDecode(
  destination: RuntimeSlice<uint8>,
  source: RuntimeSlice<uint8>,
): [RuntimeSlice<uint8>, GoError | undefined] {
  const decoded: uint8[] = [];
  const failure = decode(source.length, (index) => source.get(index), (byte) => decoded.push(byte));
  return [destination.append(0, decoded), failure];
}

export function DecodeString(source: gostring): [RuntimeSlice<uint8>, GoError | undefined] {
  const length = Number(source.sourceLength());
  const decoded = RuntimeSlice.make<uint8>(Math.floor(length / 2), null, 0);
  let written = 0;
  const failure = decode(length, (index) => source.read(index), (byte) => {
    decoded.set(written, byte);
    written += 1;
  });
  return [decoded.slice(0, written, null), failure];
}

function decode(
  length: number,
  read: (index: number) => uint8,
  write: (byte: uint8) => void,
): GoError | undefined {
  for (let index = 0; index < length; index += 2) {
    const firstByte = read(index);
    const first = decodeDigit(firstByte);
    if (first === undefined) return invalidByte(firstByte);
    if (index + 1 === length) return errLength;
    const secondByte = read(index + 1);
    const second = decodeDigit(secondByte);
    if (second === undefined) return invalidByte(secondByte);
    write((first << 4) | second);
  }
  return undefined;
}

export function EncodeToString(source: RuntimeSlice<uint8>): gostring {
  let result = "";
  for (let index = 0; index < source.length; index += 1) {
    const byte = source.get(index);
    result += digits.charAt(Math.floor(byte / 16)) + digits.charAt(byte % 16);
  }
  return GoString.fromText(result);
}

function decodeDigit(value: uint8): number | undefined {
  if (value >= 0x30 && value <= 0x39) {
    return value - 0x30;
  }
  if (value >= 0x61 && value <= 0x66) {
    return value - 0x61 + 10;
  }
  if (value >= 0x41 && value <= 0x46) {
    return value - 0x41 + 10;
  }
  return undefined;
}

function invalidByte(value: uint8): ProviderError {
  const codePoint = `U+${value.toString(16).toUpperCase().padStart(4, "0")}`;
  const suffix = IsPrint(value) ? ` '${encodeRune(value)}'` : "";
  return ProviderError.fromText(`encoding/hex: invalid byte: ${codePoint}${suffix}`);
}
