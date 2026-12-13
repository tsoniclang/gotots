import { GoString } from "@gotots/runtime/string-value.js";
import assert from "node:assert/strict";
import test from "node:test";
import type { int64 } from "../src/internal/scalars.js";

import type { CancelCauseFunc } from "../src/context.js";
import type { WalkDirFunc } from "../src/io/fs.js";
import { RegexpReplaceAllStringFuncCanonical } from "../src/internal/facets/provider-regexp.js";
import {
  IoFsFileInfoToDirEntryDirect,
  type ProviderFileInfo,
} from "../src/internal/facets/provider-io-fs-direct.js";
import {
  StringsContainsFuncCanonical,
  StringsIndexFuncCanonical,
  StringsLastIndexFuncCanonical,
  StringsMapCanonical,
  StringsTrimFuncCanonical,
  StringsTrimLeftFuncCanonical,
  StringsTrimRightFuncCanonical,
} from "../src/internal/facets/provider-strings.js";
import { SyscallErrnoIsCanonical } from "../src/internal/facets/provider-syscall.js";
import { permission } from "../src/internal/portable/errors/sentinel.js";
import { MustCompile } from "../src/regexp.js";
import { EPERM } from "../src/syscall.js";
import { ProviderInterfaceValue } from "../src/internal/portable/io/value.js";

test("provider named callables keep source arity", () => {
  const cancel: NonNullable<CancelCauseFunc> = () => {};
  const walk: NonNullable<WalkDirFunc> = (
    _path,
    _entry,
    failure,
  ) => failure;

  cancel(undefined);
  assert.equal(walk(GoString.fromText("."), undefined, undefined), undefined);
});

class FileInfoValue extends ProviderInterfaceValue implements ProviderFileInfo {
  constructor() {
    super(Object.freeze({ comparable: true }));
  }

  IsDir(): boolean {
    return false;
  }

  ModTime(): never {
    throw new Error("unused test method");
  }

  Mode(): never {
    throw new Error("unused test method");
  }

  Name(): GoString {
    return GoString.fromText("entry");
  }

  Size(): int64 {
    return 3n;
  }

  Sys(): undefined {
    return undefined;
  }
}

test("provider callable profiles transport callbacks", () => {
  const isLetterA = (rune: number): boolean => rune === 97;
  assert.equal(StringsContainsFuncCanonical(GoString.fromText("ba"), isLetterA), true);
  assert.equal(StringsIndexFuncCanonical(GoString.fromText("ba"), isLetterA), 1n);
  assert.equal(StringsLastIndexFuncCanonical(GoString.fromText("aba"), isLetterA), 2n);
  assert.equal(
    (StringsMapCanonical((rune) => rune === 97 ? 65 : rune, GoString.fromText("ab")))?.text(),
    "Ab",
  );
  assert.equal((StringsTrimFuncCanonical(GoString.fromText("aabaa"), isLetterA))?.text(), "b");
  assert.equal((StringsTrimLeftFuncCanonical(GoString.fromText("aab"), isLetterA))?.text(), "b");
  assert.equal((StringsTrimRightFuncCanonical(GoString.fromText("baa"), isLetterA))?.text(), "b");
  assert.equal(
    (RegexpReplaceAllStringFuncCanonical(
      MustCompile(GoString.fromText("[0-9]+")),
      GoString.fromText("a1b22"),
      (match) => GoString.fromText(`[${match.text()}]`),
    ))?.text(),
    "a[1]b[22]",
  );
  const entry = IoFsFileInfoToDirEntryDirect(new FileInfoValue(), []);
  assert.equal((entry?.Name())?.text(), "entry");
  assert.equal(SyscallErrnoIsCanonical(EPERM, permission), true);
});
