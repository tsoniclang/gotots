import { GoPanic } from "@gotots/runtime/panic.js";
import type { gostring, uint64 } from "@gotots/gostdlib/internal/scalars.js";

import { Uint64 } from "../math/random.js";

const firstKey = Uint64();
const secondKey = Uint64();
const thirdKey = Uint64();
const fourthKey = Uint64();
const blockSize = 128;

let seedBits: (source: Seed) => uint64;
let assignBits: (target: Seed, bits: uint64) => void;

export class Seed {
  #bits: uint64 = 0n;

  static {
    seedBits = (source) => source.#bits;
    assignBits = (target, bits) => {
      target.#bits = bits;
    };
  }
}

export function seedRepresentation(source: Seed): uint64 {
  return seedBits(source);
}

export function seedRepresentationAssign(target: Seed, source: Seed): void {
  assignBits(target, seedBits(source));
}

export function MakeSeed(): Seed {
  let bits = Uint64();
  while (bits === 0n) bits = Uint64();
  const seed = new Seed();
  assignBits(seed, bits);
  return seed;
}

export function String(seed: Seed, value: gostring): uint64 {
  let state = seedBits(seed);
  if (state === 0n) GoPanic.raiseRuntime("maphash: use of uninitialized Seed");
  const end = Number(value.sourceLength());
  for (let offset = 0; offset < end; offset += blockSize) {
    state = hashBlock(value, offset, Math.min(blockSize, end - offset), state);
  }
  return state;
}

function read32(value: gostring, offset: number): bigint {
  return BigInt((value.read(offset) | value.read(offset + 1) << 8 |
    value.read(offset + 2) << 16 | value.read(offset + 3) << 24) >>> 0);
}

function read64(value: gostring, offset: number): bigint {
  return read32(value, offset) | read32(value, offset + 4) << 32n;
}

function mix(left: bigint, right: bigint): bigint {
  const product = left * right;
  return BigInt.asUintN(64, (product >> 64n) ^ product);
}

function hashBlock(value: gostring, start: number, length: number, state: uint64): uint64 {
  const end = start + length;
  let seed = state ^ firstKey;
  let left: bigint;
  let right: bigint;
  if (length < 4) {
    left = BigInt(value.read(start) | value.read(start + (length >> 1)) << 8 | value.read(end - 1) << 16);
    right = 0n;
  } else if (length < 8) {
    left = read32(value, start);
    right = length === 4 ? left : read32(value, end - 4);
  } else if (length <= 16) {
    left = read64(value, start);
    right = length === 8 ? left : read64(value, end - 8);
  } else {
    let cursor = start;
    if (length > 48) {
      let secondary = seed;
      let tertiary = seed;
      while (end - cursor > 48) {
        seed = mix(read64(value, cursor) ^ secondKey, read64(value, cursor + 8) ^ seed);
        secondary = mix(read64(value, cursor + 16) ^ thirdKey, read64(value, cursor + 24) ^ secondary);
        tertiary = mix(read64(value, cursor + 32) ^ fourthKey, read64(value, cursor + 40) ^ tertiary);
        cursor += 48;
      }
      seed ^= secondary ^ tertiary;
    }
    while (end - cursor > 16) {
      seed = mix(read64(value, cursor) ^ secondKey, read64(value, cursor + 8) ^ seed);
      cursor += 16;
    }
    left = read64(value, end - 16);
    right = read64(value, end - 8);
  }
  return mix(0x1d8e4e27c47d124fn ^ BigInt(length), mix(left ^ secondKey, right ^ seed));
}
