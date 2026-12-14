import { GoPanic } from "@gotots/runtime/panic.js";
import { GoString } from "@gotots/runtime/string-value.js";
import type { gostring } from "@gotots/gostdlib/internal/scalars.js";

import { Seq } from "./iter.js";
import { findByte } from "./internal/portable/strings/byte-search.js";

export { Builder } from "./internal/portable/strings/builder.js";
export { NewReader, Reader } from "./internal/portable/strings/reader.js";
export { NewReplacer, Replacer } from "./internal/portable/strings/replacer.js";
export {
  Clone,
  Compare,
  Contains,
  ContainsFunc,
  ContainsAny,
  ContainsRune,
  Count,
  Cut,
  CutLast,
  CutPrefix,
  CutSuffix,
  EqualFold,
  HasPrefix,
  HasSuffix,
  Index,
  IndexAny,
  IndexByte,
  IndexFunc,
  IndexRune,
  LastIndex,
  LastIndexAny,
  LastIndexByte,
  LastIndexFunc,
} from "./internal/portable/strings/search.js";
export { Join, Split, SplitN, SplitSeq } from "./internal/portable/strings/split.js";
export {
  Map,
  Repeat,
  Replace,
  ReplaceAll,
  ToLower,
  ToUpper,
  ToValidUTF8,
  Trim,
  TrimFunc,
  TrimLeft,
  TrimLeftFunc,
  TrimPrefix,
  TrimRight,
  TrimRightFunc,
  TrimSpace,
  TrimSuffix,
} from "./internal/portable/strings/transform.js";

export function Lines(text: gostring): Seq<gostring> {
  return new Seq<gostring>(
    (yieldValue): void => {
      if (yieldValue === undefined) {
        GoPanic.raiseRuntime("call of nil yield function");
      }
      let remaining = text;
      while (remaining.sourceLength() > 0) {
        const newline = findByte(remaining, 10, 0);
        const line = newline < 0 ? remaining : remaining.slice(0, newline + 1);
        remaining = newline < 0 ? GoString.empty : remaining.slice(newline + 1);
        if (!yieldValue(line)) {
          return;
        }
      }
    },
  );
}
