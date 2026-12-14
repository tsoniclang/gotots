import type { gostring } from "../../scalars.js";

export function matchAt(text: gostring, pattern: gostring, start: number): boolean {
  const width = Number(pattern.sourceLength());
  if (start < 0 || start + width > text.sourceLength()) return false;
  for (let index = 0; index < width; index++) {
    if (text.read(start + index) !== pattern.read(index)) return false;
  }
  return true;
}

export function findByte(text: gostring, byte: number, start: number, reverse = false): number {
  const end = reverse ? -1 : Number(text.sourceLength());
  const step = reverse ? -1 : 1;
  for (let index = start; index !== end; index += step) {
    if (text.read(index) === byte) return index;
  }
  return -1;
}

export function findPattern(text: gostring, pattern: string, start = 0, reverse = false): number {
  const width = pattern.length;
  const length = Number(text.sourceLength());
  if (width === 0) return reverse ? length : start;
  if (width > length - start) return -1;
  const first = reverse ? length - 1 : start;
  if (width === 1) return findByte(text, pattern.charCodeAt(0), first, reverse);

  const step = reverse ? -1 : 1;
  const end = reverse ? start - 1 : length;
  const base = reverse ? width - 1 : 0;
  let matched = 0;
  let borders: number[] | undefined;
  for (let index = first; index !== end; index += step) {
    const byte = text.read(index);
    while (matched > 0 && byte !== pattern.charCodeAt(base + step * matched)) {
      if (matched === 1) {
        matched = 0;
      } else {
        borders ??= prefixLengths(pattern, base, step);
        matched = borders[matched - 1] ?? 0;
      }
    }
    if (byte === pattern.charCodeAt(base + step * matched)) matched++;
    if (matched === width) return reverse ? index : index + 1 - width;
  }
  return -1;
}

function prefixLengths(pattern: string, base: number, step: number): number[] {
  const borders = [0];
  let length = 0;
  for (let index = 1; index < pattern.length; index++) {
    const byte = pattern.charCodeAt(base + step * index);
    while (length > 0 && byte !== pattern.charCodeAt(base + step * length)) {
      length = borders[length - 1] ?? 0;
    }
    if (byte === pattern.charCodeAt(base + step * length)) length++;
    borders.push(length);
  }
  return borders;
}
