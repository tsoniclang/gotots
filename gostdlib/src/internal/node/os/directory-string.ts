import { Buffer } from "node:buffer";
import { readFileSync } from "node:fs";
import type { gostring } from "@gotots/gostdlib/internal/scalars.js";
import { GoString } from "@gotots/runtime/string-value.js";
import { toHostBytes } from "../../portable/utf8/codec.js";
import { resolveFileSystemPath } from "./filesystem.js";

export function readDirectoryString(root: gostring, name: gostring): gostring | undefined {
  const path = resolveFileSystemPath(root.text(), name.text());
  if (path === undefined) return undefined;
  const bytes = toHostBytes(GoString.fromText(path));
  const file = Buffer.from(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  let contents: string;
  try {
    contents = readFileSync(file, "latin1");
  } catch {
    return undefined;
  }
  return GoString.fromText(contents);
}
