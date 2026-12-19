import { GoString } from "@gotots/runtime/string-value.js";
import assert from "node:assert/strict";
import { Buffer } from "node:buffer";
import test from "node:test";

import { RuntimeSlice } from "@gotots/runtime/slice.js";
import { sliceValues } from "../src/internal/runtime/slice.js";
import {
  fromHostBytes,
  fromHostString,
  toHostBytes,
  toHostString,
} from "../src/internal/portable/utf8/codec.js";

import {
  Is,
  IsDigit,
  IsLetter,
  IsLower,
  IsNumber,
  IsPrint,
  IsSpace,
  IsUpper,
  In,
  Range16,
  RangeTable,
  ToLower,
  ToUpper,
  SimpleFold,
  state,
} from "../src/unicode.js";
import {
  Decode,
  DecodeRune,
  EncodeRune,
  IsSurrogate,
  RuneLen,
} from "../src/unicode/utf16.js";
import {
  AppendRune,
  DecodeRune as DecodeUTF8Rune,
  DecodeLastRuneInString,
  DecodeRuneInString,
  EncodeRune as EncodeUTF8Rune,
  FullRune,
  FullRuneInString,
  RuneError,
  RuneCount,
  RuneCountInString,
  RuneSelf,
  RuneStart,
  UTFMax,
  Valid,
  ValidString,
} from "../src/unicode/utf8.js";

test("unicode properties and case mappings match selected Go tables", () => {
  assert.equal(IsDigit(0x0665), true);
  assert.equal(IsLetter(0x4e2d), true);
  assert.equal(IsLetter(0x0035), false);
  assert.equal(IsNumber(0x2165), true);
  assert.equal(IsDigit(0x2165), false);
  assert.equal(IsPrint(0x1f642), true);
  assert.equal(IsPrint(0x0009), false);
  assert.equal(IsUpper(0x03a3), true);
  assert.equal(IsLower(0x03c2), true);
  assert.equal(IsSpace(0x3000), true);
  assert.equal(ToUpper(0x00b5), 0x039c);
  assert.equal(ToLower(0x0130), 0x0069);
  assert.equal(Is(state.Mn, 0x0301), true);
  assert.equal(Is(state.Mn, 0xe0100), true);
  assert.equal(Is(state.Mn, 0x0903), false);
  assert.equal(Is(state.Mn, 0x00e9), false);
  assert.equal(Is(state.Zs, 0x202f), true);
  assert.equal(Is(state.Nd, 0x0665), true);
  assert.equal(Is(state.Nd, 0x2165), false);
  assert.equal(Is(state.No, 0x00bd), true);
  assert.equal(Is(state.No, 0x0035), false);
  assert.equal(Is(state.Ideographic, 0x4e00), true);
  assert.equal(Is(state.Ideographic, 0x0041), false);

  const custom = new RangeTable(
    RuntimeSlice.literal([new Range16(10, 20, 2)]),
    RuntimeSlice.nil(),
    0n,
  );
  assert.equal(Is(custom, 16), true);
  assert.equal(Is(custom, 17), false);
  assert.equal(In(16, RuntimeSlice.literal([custom])), true);
  assert.equal(In(17, RuntimeSlice.literal([custom])), false);
  assert.equal(SimpleFold(0x004b), 0x006b);
  assert.equal(SimpleFold(0x006b), 0x212a);
  assert.throws(() => Is(undefined, 1));
});

test("unicode utf8 decoders preserve Go invalid-sequence widths", () => {
  assert.equal(RuneError, 0xfffd);
  assert.equal(RuneSelf, 0x80);
  assert.deepEqual(DecodeRuneInString(GoString.fromText(goText("é"))), [0x00e9, 2n]);
  assert.deepEqual(DecodeRuneInString(GoString.fromText(String.fromCharCode(0xff, 0x41))), [0xfffd, 1n]);
  assert.deepEqual(DecodeLastRuneInString(GoString.fromText(goText("A𝄞"))), [0x1d11e, 4n]);
  assert.deepEqual(DecodeLastRuneInString(GoString.fromText("")), [0xfffd, 0n]);
});

test("unicode utf8 byte operations preserve Go widths and append behavior", () => {
  const encoded = byteSlice(goText("é"));
  assert.equal(UTFMax, 4n);
  assert.deepEqual(DecodeUTF8Rune(encoded), [0x00e9, 2n]);
  assert.equal(FullRune(encoded), true);
  assert.equal(FullRune(byteSlice(String.fromCharCode(0xe2, 0x82))), false);
  assert.equal(FullRuneInString(GoString.fromText(goText("é"))), true);
  assert.equal(FullRuneInString(GoString.fromText(String.fromCharCode(0xe2, 0x82))), false);
  assert.equal(FullRuneInString(GoString.fromText(String.fromCharCode(0xe0, 0x80))), true);
  assert.equal(FullRuneInString(GoString.fromText(String.fromCharCode(0xf0, 0x90, 0x80))), false);
  assert.equal(FullRuneInString(GoString.fromText(String.fromCharCode(0xf0, 0x80))), true);
  assert.equal(RuneCount(byteSlice(String.fromCharCode(0xff, 0x41))), 2n);
  assert.equal(RuneStart(0x80), false);
  assert.equal(RuneStart(0x41), true);
  assert.equal(ValidString(GoString.fromText(goText("A🙂"))), true);
  assert.equal(ValidString(GoString.fromText(String.fromCharCode(0xff))), false);

  const target = RuntimeSlice.make<number>(4, null, 0);
  assert.equal(EncodeUTF8Rune(target, 0x1f642), 4n);
  assert.deepEqual(sliceValues(target), [0xf0, 0x9f, 0x99, 0x82]);
  assert.deepEqual(
    sliceValues(AppendRune(RuntimeSlice.literal([0x41]), 0x00e9)),
    [0x41, 0xc3, 0xa9],
  );
});

test("unicode utf16 handles valid and malformed surrogate pairs", () => {
  assert.equal(IsSurrogate(0xd800), true);
  assert.deepEqual(EncodeRune(0x1f642), [0xd83d, 0xde42]);
  assert.equal(DecodeRune(0xd83d, 0xde42), 0x1f642);
  assert.equal(DecodeRune(0xd83d, 0x41), 0xfffd);
  assert.equal(RuneLen(0xd800), -1n);
  assert.deepEqual(
    sliceValues(Decode(RuntimeSlice.literal([0x41, 0xd83d, 0xde42, 0xd800]))),
    [0x41, 0x1f642, 0xfffd],
  );
});

test("host byte conversion preserves canonical Go strings exactly", () => {
  const expected = Uint8Array.from([
    0xe2, 0x80, 0x9c,
    0xc3, 0xa9,
    0xf0, 0x9f, 0x99, 0x82,
    0x00, 0xff,
  ]);
  const value = fromHostBytes(expected);
  assert.deepEqual(toHostBytes(value), expected);
  assert.throws(() => toHostBytes(GoString.fromText("🙂")), /non-canonical Go string byte/);
});

test("host strings preserve ASCII runs, UTF-8 boundaries and replacement per malformed byte", () => {
  const run = "export const field = 42;\n".repeat(8192);
  for (const text of ["", "\0\x7f", run, "é" + run, run + "🙂", run + "π中" + run, "\ufeff\ud800X\udc00"]) {
    const expected = Buffer.from(text, "utf8");
    const bytes = fromHostString(text);
    assert.equal(bytes.text(), expected.toString("latin1"));
    assert.equal(toHostString(bytes), expected.toString("utf8"));
    const wrapped = fromHostString("[" + text + "]");
    assert.equal(toHostString(wrapped.slice(1, expected.length + 1)), expected.toString("utf8"));
  }
  const broken = GoString.fromText("a\xc0\xaf!\xe2\x82X\xf0\x9f\x99");
  assert.equal(toHostString(broken), "a��!��X���");
  assert.equal(toHostString(fromHostString("🙂").slice(1, 3)), "��");
});

function goText(value: string): string {
  return Buffer.from(value, "utf8").toString("latin1");
}

function byteSlice(value: string): RuntimeSlice<number> {
  return RuntimeSlice.literal([...value].map((character) => character.charCodeAt(0)));
}
test("UTF-8 validity distinguishes a real replacement rune from broken bytes", () => {
  const valid = String.fromCharCode(0xef, 0xbf, 0xbd, 0xc2, 0x80);
  const invalid = valid + String.fromCharCode(0xf0, 0x90);
  assert.equal(Valid(byteSlice(valid)), true);
  assert.equal(Valid(byteSlice(invalid)), false);
  assert.equal(Valid(RuntimeSlice.nil()), true);
  assert.equal(RuneCountInString(GoString.fromText(valid)), 2n);
  assert.equal(RuneCountInString(GoString.fromText(invalid)), 4n);
});
