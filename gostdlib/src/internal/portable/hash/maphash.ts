import { GoPanic } from "@gotots/runtime/panic.js";
import type { gostring, uint64 } from "@gotots/gostdlib/internal/scalars.js";

import { Uint64 } from "../math/random.js";
import { foldProduct, packWord, splitWord, type Word } from "./word.js";

const firstKey = splitWord(Uint64());
const secondKey = splitWord(Uint64());
const thirdKey = splitWord(Uint64());
const fourthKey = splitWord(Uint64());
const lengthKey = splitWord(0x1d8e4e27c47d124fn);
const zero: Readonly<Word> = splitWord(0n);
const blockSize = 128;

let seedBits: (source: Seed) => Readonly<Word>;
let assignBits: (target: Seed, bits: Readonly<Word>) => void;

export class Seed {
  #bits = zero;

  static {
    seedBits = (source) => source.#bits;
    assignBits = (target, bits) => {
      target.#bits = bits;
    };
  }
}

export function seedRepresentation(source: Seed): uint64 {
  return packWord(seedBits(source));
}

export function seedRepresentationAssign(target: Seed, source: Seed): void {
  assignBits(target, seedBits(source));
}

export function MakeSeed(): Seed {
  let bits = Uint64();
  while (bits === 0n) bits = Uint64();
  const seed = new Seed();
  assignBits(seed, splitWord(bits));
  return seed;
}

export function String(seed: Seed, value: gostring): uint64 {
  const initial = seedBits(seed);
  if ((initial.low | initial.high) === 0) GoPanic.raiseRuntime("maphash: use of uninitialized Seed");
  const state = { low: initial.low, high: initial.high };
  const end = Number(value.sourceLength());
  for (let offset = 0; offset < end; offset += blockSize) {
    hashBlock(value, offset, Math.min(blockSize, end - offset), state);
  }
  return packWord(state);
}

function read32(value: gostring, offset: number): number {
  return value.read(offset) | value.read(offset + 1) << 8 |
    value.read(offset + 2) << 16 | value.read(offset + 3) << 24;
}

function mixBlock(value: gostring, offset: number, key: Readonly<Word>, state: Word): void {
  foldProduct(state,
    read32(value, offset) ^ key.low, read32(value, offset + 4) ^ key.high,
    read32(value, offset + 8) ^ state.low, read32(value, offset + 12) ^ state.high,
  );
}

function hashBlock(value: gostring, start: number, length: number, state: Word): void {
  const end = start + length;
  state.low ^= firstKey.low;
  state.high ^= firstKey.high;
  if (length <= 16) {
    const leftLow = length < 4
      ? value.read(start) | value.read(start + (length >> 1)) << 8 | value.read(end - 1) << 16
      : read32(value, start);
    const leftHigh = length < 8 ? 0 : read32(value, start + 4);
    const last = end - (length < 8 ? 4 : 8);
    const rightLow = length < 4 ? 0 : last === start ? leftLow : read32(value, last);
    const rightHigh = length < 8 ? 0 : last === start ? leftHigh : read32(value, last + 4);
    foldProduct(state, leftLow ^ secondKey.low, leftHigh ^ secondKey.high,
      rightLow ^ state.low, rightHigh ^ state.high);
  } else {
    let cursor = start;
    if (length > 48) {
      const secondary = { low: state.low, high: state.high };
      const tertiary = { low: state.low, high: state.high };
      while (end - cursor > 48) {
        mixBlock(value, cursor, secondKey, state);
        mixBlock(value, cursor + 16, thirdKey, secondary);
        mixBlock(value, cursor + 32, fourthKey, tertiary);
        cursor += 48;
      }
      state.low ^= secondary.low ^ tertiary.low;
      state.high ^= secondary.high ^ tertiary.high;
    }
    while (end - cursor > 16) {
      mixBlock(value, cursor, secondKey, state);
      cursor += 16;
    }
    mixBlock(value, end - 16, secondKey, state);
  }
  foldProduct(state, lengthKey.low ^ length, lengthKey.high, state.low, state.high);
}
