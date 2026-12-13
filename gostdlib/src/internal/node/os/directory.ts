import type { GoError } from "@gotots/runtime/interface-value.js";
import { GoString } from "@gotots/runtime/string-value.js";
import { Buffer } from "node:buffer";
import { randomInt } from "node:crypto";
import { chmodSync, mkdirSync, statSync } from "node:fs";
import { Is } from "../../../errors.js";
import { FileMode, ModeSetgid, ModeSetuid, ModeSticky, PathError, state } from "../../../io/fs.js";
import { Errno } from "../../../syscall.js";
import { errnoError } from "../../portable/syscall/errno.js";
import { toHostBytes } from "../../portable/utf8/codec.js";
import { ProviderError } from "../../runtime/error.js";
import type { gostring } from "../../scalars.js";
import { temporaryDirectory } from "./environment.js";

const invalidPattern = ProviderError.fromText("pattern contains path separator");

export function syscallMode(permissions: FileMode): number {
  const bits = permissions.value;
  return (bits & 0o777)
    | ((bits & ModeSetuid.value) === 0 ? 0 : 0o4000)
    | ((bits & ModeSetgid.value) === 0 ? 0 : 0o2000)
    | ((bits & ModeSticky.value) === 0 ? 0 : 0o1000);
}

export function permissionBits(mode: number): number {
  return (mode & 0o777)
    | ((mode & 0o4000) === 0 ? 0 : ModeSetuid.value)
    | ((mode & 0o2000) === 0 ? 0 : ModeSetgid.value)
    | ((mode & 0o1000) === 0 ? 0 : ModeSticky.value);
}

function pathFailure(operation: string, path: gostring, failure: unknown): PathError {
  if (failure instanceof Error && "errno" in failure &&
      typeof failure.errno === "number" && failure.errno < 0) {
    return new PathError(GoString.fromText(operation), path, errnoError(new Errno(BigInt(-failure.errno))));
  }
  if (failure instanceof TypeError && path.text().includes("\0")) {
    return new PathError(GoString.fromText(operation), path, errnoError(new Errno(22n)));
  }
  throw failure;
}

export function changeMode(path: gostring, permissions: FileMode): GoError | undefined {
  try {
    chmodSync(Buffer.from(toHostBytes(path)), syscallMode(permissions));
    return undefined;
  } catch (failure) {
    return pathFailure("chmod", path, failure);
  }
}

export function makeDirectory(path: gostring, permissions: FileMode): GoError | undefined {
  try {
    mkdirSync(Buffer.from(toHostBytes(path)), { mode: syscallMode(permissions) });
    return undefined;
  } catch (failure) {
    return pathFailure("mkdir", path, failure);
  }
}

export function makeTemporaryDirectory(
  parent: gostring,
  pattern: gostring,
): [gostring, GoError | undefined] {
  const directory = parent.text().length === 0 ? temporaryDirectory() : parent;
  const raw = pattern.text();
  if (raw.includes("/")) {
    return [GoString.empty, new PathError(GoString.fromText("mkdirtemp"), pattern, invalidPattern)];
  }
  const star = raw.lastIndexOf("*");
  const prefix = directory.text() + (directory.text().endsWith("/") ? "" : "/")
    + (star < 0 ? raw : raw.slice(0, star));
  const suffix = star < 0 ? "" : raw.slice(star + 1);
  const permissions = new FileMode(0o700);
  for (let attempt = 0; attempt < 10000; attempt++) {
    const leaf = GoString.fromText(prefix + randomInt(0x1_0000_0000) + suffix);
    const failure = makeDirectory(leaf, permissions);
    if (failure === undefined) {
      return [leaf, undefined];
    }
    if (Is(failure, state.ErrExist)) {
      continue;
    }
    if (Is(failure, state.ErrNotExist)) {
      try {
        statSync(Buffer.from(toHostBytes(directory)));
      } catch (cause) {
        const parentFailure = pathFailure("stat", directory, cause);
        if (Is(parentFailure, state.ErrNotExist)) {
          return [GoString.empty, parentFailure];
        }
      }
    }
    return [GoString.empty, failure];
  }
  const path = GoString.fromText(prefix + "*" + suffix);
  return [GoString.empty, new PathError(GoString.fromText("mkdirtemp"), path, state.ErrExist)];
}
