import { GoString } from "@gotots/runtime/string-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { bool, gostring, int, int32 } from "@gotots/gostdlib/internal/scalars.js";

import { hostInteger } from "../../host-integer.js";

import { ToLower as lowerRune, ToUpper as upperRune } from "../unicode/case.js";
import { IsSpace } from "../unicode/properties.js";
import {
  decodeRuneAt,
  encodeRune,
  runeBoundaries,
} from "../utf8/codec.js";
import { findByPredicate, HasPrefix, HasSuffix } from "./search.js";

export function Map(
  mapping: ((rune: int32) => int32) | undefined,
  text: gostring,
): gostring {
  if (mapping === undefined && Number(text.sourceLength()) > 0) {
    GoPanic.raiseRuntime("call of nil mapping function");
  }
  let result = "";
  for (let index = 0; index < Number(text.sourceLength()); ) {
    const [rune, width] = decodeRuneAt(text, index);
    const mapped = mapping?.(rune) ?? rune;
    if (mapped >= 0) {
      result += encodeRune(mapped);
    }
    index += Math.max(1, hostInteger(width));
  }
  return GoString.fromText(result);
}

export function Repeat(text: gostring, count: int): gostring {
  if (count < 0n) {
    GoPanic.raiseRuntime("strings: negative Repeat count");
  }
  const hostCount = hostInteger(count);
  if (Number(text.sourceLength()) !== 0 && hostCount > Math.floor(0x1fffffff / Number(text.sourceLength()))) {
    GoPanic.raiseRuntime("strings: Repeat output length overflow");
  }
  if (count === 1n) return text;
  return GoString.fromText(text.text().repeat(hostCount));
}

export function Replace(
  text: gostring,
  oldText: gostring,
  newText: gostring,
  count: int,
): gostring {
  if (count === 0n) {
    return text;
  }
  const limit = count < 0n ? Number.POSITIVE_INFINITY : hostInteger(count);
  const source = text.text();
  const pattern = oldText.text();
  if (pattern.length === 0) {
    const replacement = newText.text();
    const boundaries = runeBoundaries(text);
    let result = "";
    let replacements = 0;
    for (let index = 0; index < boundaries.length; index += 1) {
      const boundary = boundaries[index] ?? Number(text.sourceLength());
      if (replacements < limit) {
        result += replacement;
        replacements += 1;
      }
      const next = boundaries[index + 1];
      if (next !== undefined) {
        result += source.slice(boundary, next);
      }
    }
    return GoString.fromText(result);
  }

  let result = "";
  let start = 0;
  let replacements = 0;
  let replacement: string | undefined;
  while (replacements < limit) {
    const index = source.indexOf(pattern, start);
    if (index < 0) {
      break;
    }
    replacement ??= newText.text();
    result += source.slice(start, index) + replacement;
    start = index + pattern.length;
    replacements += 1;
  }
  return replacements === 0 ? text : GoString.fromText(result + source.slice(start));
}

export function ReplaceAll(text: gostring, oldText: gostring, newText: gostring): gostring {
  return Replace(text, oldText, newText, -1n);
}

export function ToLower(text: gostring): gostring {
  return Map(lowerRune, text);
}

export function ToUpper(text: gostring): gostring {
  return Map(upperRune, text);
}

export function ToValidUTF8(text: gostring, replacement: gostring): gostring {
  let result = "";
  const source = text.text();
  let substitute: string | undefined;
  let invalid = false;
  for (let index = 0; index < Number(text.sourceLength()); ) {
    const [rune, width] = decodeRuneAt(text, index);
    if (rune === 0xfffd && width === 1n && text.read(index) >= 0x80) {
      if (!invalid) {
        substitute ??= replacement.text();
        result += substitute;
        invalid = true;
      }
      index += 1;
      continue;
    }
    invalid = false;
    result += source.slice(index, index + Math.max(1, hostInteger(width)));
    index += Math.max(1, hostInteger(width));
  }
  return GoString.fromText(result);
}

export function Trim(text: gostring, cutset: gostring): gostring {
  const set = cutsetPredicate(cutset);
  return TrimFunc(text, set);
}

export function TrimLeft(text: gostring, cutset: gostring): gostring {
  return TrimLeftFunc(text, cutsetPredicate(cutset));
}

export function TrimRight(text: gostring, cutset: gostring): gostring {
  return TrimRightFunc(text, cutsetPredicate(cutset));
}

export function TrimFunc(
  text: gostring,
  predicate: ((rune: int32) => bool) | undefined,
): gostring {
  return TrimRightFunc(TrimLeftFunc(text, predicate), predicate);
}

export function TrimLeftFunc(
  text: gostring,
  predicate: ((rune: int32) => bool) | undefined,
): gostring {
  const index = findByPredicate(text, predicate, false, false);
  return index < 0n ? GoString.empty : text.slice(hostInteger(index));
}

export function TrimRightFunc(
  text: gostring,
  predicate: ((rune: int32) => bool) | undefined,
): gostring {
  const index = findByPredicate(text, predicate, false, true);
  if (index < 0n) {
    return GoString.empty;
  }
  const hostIndex = hostInteger(index);
  const [, width] = decodeRuneAt(text, hostIndex);
  return text.slice(0, hostIndex + Math.max(1, hostInteger(width)));
}

export function TrimSpace(text: gostring): gostring {
  return TrimFunc(text, IsSpace);
}

export function TrimPrefix(text: gostring, prefix: gostring): gostring {
  return HasPrefix(text, prefix) ? text.slice(Number(prefix.sourceLength())) : text;
}

export function TrimSuffix(text: gostring, suffix: gostring): gostring {
  return HasSuffix(text, suffix) ? text.slice(0, Number(text.sourceLength()) - Number(suffix.sourceLength())) : text;
}

function cutsetPredicate(cutset: gostring): (rune: int32) => bool {
  const runes = new Set<int32>();
  for (let index = 0; index < Number(cutset.sourceLength()); ) {
    const [rune, width] = decodeRuneAt(cutset, index);
    runes.add(rune);
    index += Math.max(1, hostInteger(width));
  }
  return (rune: int32): bool => runes.has(rune);
}
