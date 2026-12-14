import assert from "node:assert/strict";
import test from "node:test";

import { GoString } from "@gotots/runtime/string-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import { MakeSeed, String as hashString } from "../src/hash/maphash.js";
import { SeedOperations } from "../src/internal/facets/named-hash-maphash.js";
import { foldProduct, packWord, splitWord } from "../src/internal/portable/hash/word.js";

test("maphash folds every product column including carries above 32 bits", () => {
  const values = [
    0n, 1n, 0xffffn, 0x10000n, 0xffff_ffffn, 0x1_0000_0000n,
    0x7fff_ffff_ffff_ffffn, 0x8000_0000_0000_0000n,
    0xffff_ffff_ffff_ffffn, 0xaaaa_5555_aaaa_5555n, 0x5555_aaaa_5555_aaaan,
  ];
  let bits = 0x8765_4321_fedc_ba98n;
  for (let index = 0; index < 192; index++) {
    bits = BigInt.asUintN(64, bits * 6364136223846793005n + 1442695040888963407n);
    values.push(bits);
  }
  const result = splitWord(0n);
  for (const left of values) {
    const first = splitWord(left);
    assert.equal(packWord(first), left);
    for (const right of values) {
      const second = splitWord(right);
      foldProduct(result, first.low, first.high, second.low, second.high);
      const product = left * right;
      assert.equal(packWord(result), BigInt.asUintN(64, product ^ (product >> 64n)));
    }
  }
});

test("maphash seeds copy, assign and reject the zero seed", () => {
  const seed = MakeSeed();
  const copy = SeedOperations.$copy(seed);
  const zero = SeedOperations.$zero();
  const sample = GoString.fromText("alpha");
  assert.notEqual(seed, copy);
  assert.equal(SeedOperations.$equal(seed, copy), true);
  assert.equal(SeedOperations.$hash(seed), SeedOperations.$hash(copy));
  assert.equal(hashString(seed, sample), hashString(copy, sample));
  assert.notEqual(hashString(seed, GoString.empty), 0n);
  SeedOperations.$assign(copy, zero);
  assert.equal(SeedOperations.$equal(seed, copy), false);
  assert.throws(() => hashString(copy, GoString.empty), GoPanic);
  SeedOperations.$assign(copy, seed);
  assert.equal(SeedOperations.$equal(seed, copy), true);
});

test("maphash observes all raw bytes including block boundaries and sliced offsets", () => {
  const seed = MakeSeed();
  const peer = MakeSeed();
  const hashes = new Set<bigint>();
  for (const length of [1, 2, 3, 4, 5, 8, 9, 16, 17, 48, 49, 127, 128, 129, 256, 257]) {
    const text = "\x80".repeat(length);
    const sample = GoString.fromText(text);
    const expected = hashString(seed, sample);
    assert.equal(expected, BigInt.asUintN(64, expected));
    assert.equal(expected, hashString(seed, GoString.fromText("<" + text + ">").slice(1, length + 1)));
    assert.notEqual(expected, hashString(peer, sample));
    for (let index = 0; index < length; index++) {
      const modified = text.slice(0, index) + "\xff" + text.slice(index + 1);
      const actual = hashString(seed, GoString.fromText(modified));
      assert.notEqual(expected, actual);
      assert.equal(hashes.has(actual), false);
      hashes.add(actual);
    }
  }
});
