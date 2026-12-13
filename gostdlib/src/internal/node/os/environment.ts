import { GoString } from "@gotots/runtime/string-value.js";
import { fromHostString, toHostString } from "../../portable/utf8/codec.js";
import { homedir } from "node:os";
import { join } from "node:path";
import type { GoError } from "@gotots/runtime/interface-value.js";
import type { gostring } from "@gotots/gostdlib/internal/scalars.js";
import { nodeError } from "./error.js";

export function executable(): [gostring, GoError | undefined] {
  return [fromHostString(process.execPath), undefined];
}

export function environment(name: gostring): [gostring, boolean] {
  const key = toHostString(name);
  if (key.length === 0 || key.includes("=") || key.includes("\0") || !Object.hasOwn(process.env, key)) {
    return [GoString.empty, false];
  }
  const value = process.env[key];
  return value === undefined ? [GoString.empty, false] : [fromHostString(value), true];
}

export function processArguments(): readonly gostring[] {
  return process.argv.slice(1).map(fromHostString);
}

export function workingDirectory(): [gostring, GoError | undefined] {
  try {
    return [fromHostString(process.cwd()), undefined];
  } catch {
    return [GoString.empty, nodeError("operation", "getwd")];
  }
}

export function temporaryDirectory(): gostring {
  return fromHostString(process.env.TMPDIR || "/tmp");
}

export function userCacheDirectory(): [gostring, GoError | undefined] {
  const configured = process.env.XDG_CACHE_HOME;
  if (configured !== undefined && configured.length > 0) {
    return [fromHostString(configured), undefined];
  }
  const home = homedir();
  if (home.length === 0) {
    return [GoString.empty, nodeError("operation", "usercachedir")];
  }
  return [fromHostString(join(home, ".cache")), undefined];
}
