import { GoString } from "@gotots/runtime/string-value.js";
import type { gostring } from "../../scalars.js";
import { hostInteger } from "../../host-integer.js";
import { decodeRuneAt, encodeRune, RuneError, validRune } from "../utf8/codec.js";

export function decodeTagValue(value: gostring): gostring | undefined {
  const text = value.text();
  const end = Number(value.sourceLength()) - 1;
  let index = 1;
  let result = "";
  let hasEscape = false;
  while (index < end) {
    const byte = value.read(index);
    if (byte === 0x0a || byte === 0x0d) {
      return undefined;
    }
    if (byte === 0x5c) {
      const escaped = unquoteEscape(text, index + 1);
      if (escaped === undefined || escaped.next > end) {
        return undefined;
      }
      hasEscape = true;
      result += escaped.value;
      index = escaped.next;
      continue;
    }
    if (text[index] === '"') {
      return undefined;
    }
    const [rune, width] = decodeRuneAt(value, index);
    if (rune === RuneError && width === 1n) {
      return undefined;
    }
    result += text.slice(index, index + hostInteger(width));
    index += hostInteger(width);
  }
  return hasEscape ? GoString.fromText(result) : value.slice(1, end);
}

type UnquotedEscape = {
  readonly value: string;
  readonly next: number;
};

function unquoteEscape(
  source: string,
  index: number,
): UnquotedEscape | undefined {
  const simple = source[index];
  const replacements: Readonly<Record<string, string>> = {
    a: "\x07",
    b: "\b",
    f: "\f",
    n: "\n",
    r: "\r",
    t: "\t",
    v: "\x0b",
    "\\": "\\",
    '"': '"',
  };
  const replacement = simple === undefined ? undefined : replacements[simple];
  if (replacement !== undefined) {
    return { value: replacement, next: index + 1 };
  }
  if (simple === "x") {
    return numericEscape(source, index + 1, 2, 16, false);
  }
  if (simple === "u") {
    return numericEscape(source, index + 1, 4, 16, true);
  }
  if (simple === "U") {
    return numericEscape(source, index + 1, 8, 16, true);
  }
  if (simple !== undefined && simple >= "0" && simple <= "7") {
    return numericEscape(source, index, 3, 8, false);
  }
  return undefined;
}

function numericEscape(
  source: string,
  index: number,
  width: number,
  base: number,
  unicode: boolean,
): UnquotedEscape | undefined {
  const digits = source.slice(index, index + width);
  if (digits.length !== width || !validDigits(digits, base)) {
    return undefined;
  }
  const value = Number.parseInt(digits, base);
  if ((!unicode && value > 0xff) || (unicode && !validRune(value))) {
    return undefined;
  }
  return {
    value: unicode ? encodeRune(value) : String.fromCharCode(value),
    next: index + width,
  };
}

function validDigits(value: string, base: number): boolean {
  const pattern = base === 16 ? /^[0-9a-fA-F]+$/ : /^[0-7]+$/;
  return pattern.test(value);
}
