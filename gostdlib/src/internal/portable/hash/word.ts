import type { uint64 } from "@gotots/gostdlib/internal/scalars.js";

export interface Word {
  low: number;
  high: number;
}

export function splitWord(bits: uint64): Word {
  return { low: Number(bits & 0xffff_ffffn) | 0, high: Number(bits >> 32n) | 0 };
}

export function packWord(word: Readonly<Word>): uint64 {
  return BigInt(word.low >>> 0) | (BigInt(word.high >>> 0) << 32n);
}

const base = 0x1_0000;
const mask = base - 1;

export function foldProduct(
  output: Word,
  leftLow: number,
  leftHigh: number,
  rightLow: number,
  rightHigh: number,
): void {
  const left0 = leftLow & mask;
  const left1 = leftLow >>> 16;
  const left2 = leftHigh & mask;
  const left3 = leftHigh >>> 16;
  const right0 = rightLow & mask;
  const right1 = rightLow >>> 16;
  const right2 = rightHigh & mask;
  const right3 = rightHigh >>> 16;
  const column0 = left0 * right0;
  const column1 = left0 * right1 + left1 * right0 + (column0 >>> 16);
  const column2 = left0 * right2 + left1 * right1 + left2 * right0 + Math.floor(column1 / base);
  const column3 = left0 * right3 + left1 * right2 + left2 * right1 + left3 * right0 + Math.floor(column2 / base);
  const column4 = left1 * right3 + left2 * right2 + left3 * right1 + Math.floor(column3 / base);
  const column5 = left2 * right3 + left3 * right2 + Math.floor(column4 / base);
  const column6 = left3 * right3 + Math.floor(column5 / base);
  output.low = ((column0 ^ column4) & mask) | ((column1 ^ column5) << 16);
  output.high = ((column2 ^ column6) & mask) | ((column3 ^ (column6 >>> 16)) << 16);
}
