import { GoString } from "@gotots/runtime/string-value.js";
import type {
  GoError,
  GoInterfaceValue,
} from "@gotots/runtime/interface-value.js";
import { GoMapHash } from "@gotots/runtime/map.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type {
  bool,
  gostring,
  int,
  int64,
  uint32,
  uint8,
} from "@gotots/gostdlib/internal/scalars.js";

import { ProviderError } from "../internal/runtime/error.js";
import {
  closed,
  exists,
  invalid,
  notExists,
  permission,
} from "../internal/portable/errors/sentinel.js";
import { WrappedProviderError } from "../internal/portable/errors/tree.js";
import { DirectoryFile } from "../internal/portable/io/filesystem.js";
import { ProviderInterfaceValue } from "../internal/portable/io/value.js";
import { goInterfaceEqual } from "../internal/runtime/interface.js";
import {
  byteSlice,
  sliceValues,
} from "../internal/runtime/slice.js";
import { state as ioState } from "../io.js";
import type { Time } from "../time.js";

export class FileMode {
  constructor(readonly value: uint32) {}

  IsDir(): bool {
    return (this.value & ModeDir.value) !== 0;
  }

  IsRegular(): bool {
    return (this.value & modeTypeMask) === 0;
  }

  String(): gostring {
    const typeLetters = "dalTLDpSugct?";
    let result = "";
    for (let index = 0; index < typeLetters.length; index += 1) {
      const mask = 2 ** (31 - index);
      if ((this.value & mask) !== 0) {
        result += typeLetters[index] ?? "";
      }
    }
    if (result === "") {
      result = "-";
    }
    const permissionLetters = "rwxrwxrwx";
    for (let index = 0; index < permissionLetters.length; index += 1) {
      const mask = 2 ** (8 - index);
      result += (this.value & mask) !== 0
        ? permissionLetters[index] ?? ""
        : "-";
    }
    return GoString.fromText(result);
  }

  Type(): FileMode {
    return new FileMode((this.value & modeTypeMask) >>> 0);
  }
}

export const ModeDir = new FileMode(0x8000_0000);
export const ModeSymlink = new FileMode(0x0800_0000);
export const ModeDevice = new FileMode(0x0400_0000);
export const ModeNamedPipe = new FileMode(0x0200_0000);
export const ModeSocket = new FileMode(0x0100_0000);
export const ModeSetuid = new FileMode(0x0080_0000);
export const ModeSetgid = new FileMode(0x0040_0000);
export const ModeCharDevice = new FileMode(0x0020_0000);
export const ModeSticky = new FileMode(0x0010_0000);
export const ModeIrregular = new FileMode(0x0008_0000);

const modeTypeMask = ModeDir.value | ModeDevice.value | ModeSymlink.value | ModeNamedPipe.value
  | ModeSocket.value | ModeCharDevice.value | ModeIrregular.value;

export interface DirEntry extends GoInterfaceValue {
  Info(): [FileInfo | undefined, GoError | undefined];
  IsDir(): bool;
  Name(): gostring;
  Type(): FileMode;
}

export interface FS extends GoInterfaceValue {
  Open(name: gostring): [File | undefined, GoError | undefined];
}

export interface File extends GoInterfaceValue {
  Close(): GoError | undefined;
  Read(buffer: RuntimeSlice<uint8>): [int, GoError | undefined];
  Stat(): [FileInfo | undefined, GoError | undefined];
}

export interface FileInfo extends GoInterfaceValue {
  IsDir(): bool;
  ModTime(): Time;
  Mode(): FileMode;
  Name(): gostring;
  Size(): int64;
  Sys(): GoInterfaceValue | undefined;
}

const pathErrorType = Object.freeze({ comparable: true });

export class PathError extends WrappedProviderError {
  constructor(
    public Op: gostring,
    public Path: gostring,
    public Err: GoError | undefined,
  ) {
    super(pathErrorType);
  }

  static $make(
    operation: gostring,
    path: gostring,
    failure: GoError | undefined,
  ): PathError {
    return new PathError(operation, path, failure);
  }

  static $copy(source: PathError): PathError {
    return new PathError(source.Op, source.Path, source.Err);
  }

  static $assign(target: PathError, source: PathError): void {
    const operation = source.Op;
    const path = source.Path;
    const failure = source.Err;
    target.Op = operation;
    target.Path = path;
    target.Err = failure;
  }

  static $equal(left: PathError, right: PathError): boolean {
    return left.Op.text() === right.Op.text() &&
      left.Path.text() === right.Path.text() &&
      goInterfaceEqual(left.Err, right.Err);
  }

  static $hash(source: PathError): number {
    let hash = GoMapHash.string(source.Op.text());
    hash = GoMapHash.mix(hash, GoMapHash.string(source.Path.text()));
    return GoMapHash.mix(hash, source.Err?.$go$hash() ?? 0);
  }

  static $storageOf(source: PathError): PathError {
    return source;
  }

  static $fromStorage(source: PathError): PathError {
    return source;
  }

  static Error(receiver: PathError | undefined): gostring {
    if (receiver === undefined) {
      return GoString.fromText("<nil>");
    }
    return receiver.Error();
  }

  Error(): gostring {
    const detail = this.Err?.Error().text() ?? "<nil>";
    if (this.Op.text() === "") {
      return GoString.fromText(`${this.Path.text()}: ${detail}`);
    }
    if (this.Path.text() === "") {
      return GoString.fromText(`${this.Op.text()}: ${detail}`);
    }
    return GoString.fromText(`${this.Op.text()} ${this.Path.text()}: ${detail}`);
  }

  Unwrap(): GoError | undefined {
    return this.Err;
  }

  static Unwrap(receiver: PathError | undefined): GoError | undefined {
    if (receiver === undefined) {
      GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
    }
    return receiver.Unwrap();
  }
}

export type WalkDirFunc = ((
  path: gostring,
  entry: DirEntry | undefined,
  failure: GoError | undefined,
) => GoError | undefined) | undefined;

export const state: {
  ErrClosed: GoError;
  ErrExist: GoError;
  ErrInvalid: GoError;
  ErrNotExist: GoError;
  ErrPermission: GoError;
  SkipAll: GoError;
  SkipDir: GoError;
} = {
  ErrClosed: closed,
  ErrExist: exists,
  ErrInvalid: invalid,
  ErrNotExist: notExists,
  ErrPermission: permission,
  SkipAll: ProviderError.fromText("skip everything and stop the walk"),
  SkipDir: ProviderError.fromText("skip this directory"),
};

const dirEntryType = Object.freeze({ comparable: true });

class InfoDirEntry extends ProviderInterfaceValue implements DirEntry {
  constructor(private readonly information: FileInfo) {
    super(dirEntryType);
  }

  Info(): [FileInfo, undefined] {
    return [this.information, undefined];
  }

  IsDir(): bool {
    return this.information.IsDir();
  }

  Name(): gostring {
    return this.information.Name();
  }

  Type(): FileMode {
    return this.information.Mode().Type();
  }
}

export function FileInfoToDirEntry(information: FileInfo | undefined): DirEntry | undefined {
  return information === undefined ? undefined : new InfoDirEntry(information);
}

export function ReadDir(
  fileSystem: FS | undefined,
  name: gostring,
): [RuntimeSlice<DirEntry | undefined>, GoError | undefined] {
  const [file, openFailure] = open(fileSystem, name);
  if (openFailure !== undefined || file === undefined) {
    return [RuntimeSlice.nil<DirEntry | undefined>(), openFailure];
  }
  if (!(file instanceof DirectoryFile)) {
    file.Close();
    return [
      RuntimeSlice.nil<DirEntry | undefined>(),
      new PathError(GoString.fromText("readdir"), name, state.ErrInvalid),
    ];
  }
  const [entries, readFailure] = file.ReadDir(-1n);
  const closeFailure = file.Close();
  const values = sliceValues(entries);
  values.sort((left, right): number => {
    const leftName = left?.Name().text() ?? "";
    const rightName = right?.Name().text() ?? "";
    return leftName < rightName ? -1 : leftName > rightName ? 1 : 0;
  });
  return [
    RuntimeSlice.literal(values),
    readFailure ?? closeFailure,
  ];
}

export function ReadFile(
  fileSystem: FS | undefined,
  name: gostring,
): [RuntimeSlice<uint8>, GoError | undefined] {
  const [file, openFailure] = open(fileSystem, name);
  if (openFailure !== undefined || file === undefined) {
    return [RuntimeSlice.nil<uint8>(), openFailure];
  }

  const values: number[] = [];
  let failure: GoError | undefined;
  for (;;) {
    const buffer = RuntimeSlice.make<uint8>(32 * 1024, 32 * 1024, 0);
    const [count, readFailure] = file.Read(buffer);
    for (let index = 0; index < count; index += 1) {
      values.push(buffer.get(index));
    }
    if (readFailure !== undefined) {
      if (readFailure !== ioState.EOF) {
        failure = readFailure;
      }
      break;
    }
    if (count === 0n) {
      failure = ProviderError.fromText("multiple Read calls return no data or error");
      break;
    }
  }
  const closeFailure = file.Close();
  return [byteSlice(values), failure ?? closeFailure];
}

export function Stat(
  fileSystem: FS | undefined,
  name: gostring,
): [FileInfo | undefined, GoError | undefined] {
  const [file, openFailure] = open(fileSystem, name);
  if (openFailure !== undefined || file === undefined) {
    return [undefined, openFailure];
  }
  const [information, statFailure] = file.Stat();
  const closeFailure = file.Close();
  return [information, statFailure ?? closeFailure];
}

export function WalkDir(
  fileSystem: FS | undefined,
  root: gostring,
  visit: WalkDirFunc,
): GoError | undefined {
  const [information, statFailure] = Stat(fileSystem, root);
  const rootEntry = FileInfoToDirEntry(information);
  if (statFailure !== undefined || rootEntry === undefined) {
    return invokeWalkDir(visit, root, undefined, statFailure);
  }

  const failure = walk(fileSystem, root, rootEntry, visit);
  if (failure === state.SkipAll) {
    return undefined;
  }
  if (failure === state.SkipDir && rootEntry.IsDir()) {
    return undefined;
  }
  return failure;
}

function walk(
  fileSystem: FS | undefined,
  path: gostring,
  entry: DirEntry,
  visit: WalkDirFunc,
): GoError | undefined {
  const visitFailure = invokeWalkDir(visit, path, entry, undefined);
  if (visitFailure !== undefined) {
    return visitFailure;
  }
  if (!entry.IsDir()) {
    return undefined;
  }

  const [entries, readFailure] = ReadDir(fileSystem, path);
  if (readFailure !== undefined) {
    return invokeWalkDir(visit, path, entry, readFailure);
  }
  for (const child of sliceValues(entries)) {
    if (child === undefined) {
      continue;
    }
    const childPath = path.text() === "." ? child.Name() : GoString.fromText(`${path.text()}/${child.Name().text()}`);
    const childFailure = walk(fileSystem, childPath, child, visit);
    if (childFailure === state.SkipDir && child.IsDir()) {
      continue;
    }
    if (childFailure !== undefined) {
      return childFailure;
    }
  }
  return undefined;
}

function invokeWalkDir(
  visit: WalkDirFunc,
  path: gostring,
  entry: DirEntry | undefined,
  failure: GoError | undefined,
): GoError | undefined {
  if (visit === undefined) {
    GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
  }
  return visit(path, entry, failure);
}

function open(
  fileSystem: FS | undefined,
  name: gostring,
): [File | undefined, GoError | undefined] {
  if (fileSystem === undefined) {
    return [undefined, new PathError(GoString.fromText("open"), name, state.ErrInvalid)];
  }
  return fileSystem.Open(name);
}
