import assert from "node:assert/strict";
import test from "node:test";

import { GoString } from "@gotots/runtime/string-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import { MakeSeed, String as hashString } from "../src/hash/maphash.js";
import { SeedOperations } from "../src/internal/facets/named-hash-maphash.js";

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
