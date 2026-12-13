import { GoString } from "@gotots/runtime/string-value.js";
import assert from "node:assert/strict";
import test from "node:test";

import type {
  GoError,
  GoInterfaceValue,
} from "@gotots/runtime/interface-value.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type {
  bool,
  int,
  int64,
  uint8,
} from "../src/internal/scalars.js";
import { integerFromHost } from "../src/internal/host-integer.js";

import { Is } from "../src/errors.js";
import { IoFsReadFileDirect } from "../src/internal/facets/provider-io-fs-direct.js";
import { DirectoryFile } from "../src/internal/portable/io/filesystem.js";
import { ProviderInterfaceValue } from "../src/internal/portable/io/value.js";
import {
  bytes,
  sliceValues,
} from "../src/internal/runtime/slice.js";
import {
  FileInfoToDirEntry,
  FileMode,
  ModeDir,
  PathError,
  ReadDir,
  ReadFile,
  Stat,
  WalkDir,
  type DirEntry,
  type FS,
  type File,
  type FileInfo,
} from "../src/io/fs.js";
import { state as ioState } from "../src/io.js";
import { Time } from "../src/time.js";

const infoType = Object.freeze({ comparable: true });
const entryType = Object.freeze({ comparable: true });
const fileType = Object.freeze({ comparable: true });
const fileSystemType = Object.freeze({ comparable: true });

class TestInfo extends ProviderInterfaceValue implements FileInfo {
  constructor(
    private readonly name: string,
    private readonly size: int64,
    private readonly mode: FileMode,
  ) {
    super(infoType);
  }

  IsDir(): bool {
    return this.mode.IsDir();
  }

  ModTime(): Time {
    return new Time();
  }

  Mode(): FileMode {
    return this.mode;
  }

  Name(): GoString {
    return GoString.fromText(this.name);
  }

  Size(): int64 {
    return this.size;
  }

  Sys(): GoInterfaceValue | undefined {
    return undefined;
  }
}

class TestEntry extends ProviderInterfaceValue implements DirEntry {
  constructor(private readonly information: FileInfo) {
    super(entryType);
  }

  Info(): [FileInfo, undefined] {
    return [this.information, undefined];
  }

  IsDir(): bool {
    return this.information.IsDir();
  }

  Name(): GoString {
    return this.information.Name();
  }

  Type(): FileMode {
    return this.information.Mode().Type();
  }
}

class TestFile extends ProviderInterfaceValue implements File {
  private offset = 0;

  constructor(
    private readonly information: FileInfo,
    private readonly data: Uint8Array,
  ) {
    super(fileType);
  }

  Close(): GoError | undefined {
    return undefined;
  }

  Read(destination: RuntimeSlice<uint8>): [int, GoError | undefined] {
    if (this.offset >= this.data.length) {
      return [0n, ioState.EOF];
    }
    const count = Math.min(destination.length, this.data.length - this.offset);
    for (let index = 0; index < count; index += 1) {
      destination.set(index, this.data[this.offset + index] ?? 0);
    }
    this.offset += count;
    return [
      integerFromHost(count),
      this.offset === this.data.length ? ioState.EOF : undefined,
    ];
  }

  Stat(): [FileInfo, undefined] {
    return [this.information, undefined];
  }
}

class TestDirectory extends DirectoryFile {
  constructor(
    private readonly information: FileInfo,
    private readonly entries: readonly DirEntry[],
  ) {
    super();
  }

  Close(): GoError | undefined {
    return undefined;
  }

  Read(): [int, GoError] {
    return [0n, ioState.EOF];
  }

  Stat(): [FileInfo, undefined] {
    return [this.information, undefined];
  }

  ReadDir(): [RuntimeSlice<DirEntry | undefined>, undefined] {
    return [RuntimeSlice.literal([...this.entries]), undefined];
  }
}

class TestFS extends ProviderInterfaceValue implements FS {
  constructor() {
    super(fileSystemType);
  }

  Open(name: GoString): [File | undefined, GoError | undefined] {
    const root = new TestInfo(".", 0n, ModeDir);
    const directory = new TestInfo("dir", 0n, ModeDir);
    const first = new TestInfo("a.txt", 5n, new FileMode(0));
    const nested = new TestInfo("z.txt", 1n, new FileMode(0));
    switch (name.text()) {
      case ".":
        return [
          new TestDirectory(root, [new TestEntry(directory), new TestEntry(first)]),
          undefined,
        ];
      case "a.txt":
        return [new TestFile(first, new TextEncoder().encode("hello")), undefined];
      case "dir":
        return [new TestDirectory(directory, [new TestEntry(nested)]), undefined];
      case "dir/z.txt":
        return [new TestFile(nested, Uint8Array.of(90)), undefined];
      default:
        return [undefined, new PathError(GoString.fromText("open"), name, ioState.EOF)];
    }
  }
}

test("ReadFile reads into the returned storage and grows only on exhaustion", () => {
  const name = GoString.fromText("bytes");
  for (const direct of [true, false]) {
    for (const size of [5n, 2n, undefined]) {
      for (const failure of [ioState.EOF, ioState.ErrUnexpectedEOF]) {
        const windows: RuntimeSlice<uint8>[] = [];
        let offset = 0;
        let closes = 0;
        let stats = 0;
        class OpenFile extends ProviderInterfaceValue implements File {
          constructor() {
            super(fileType);
          }
          Stat(): [FileInfo | undefined, GoError | undefined] {
            stats++;
            return size === undefined
              ? [undefined, ioState.ErrUnexpectedEOF]
              : [new TestInfo("bytes", size, new FileMode(0)), undefined];
          }
          Read(target: RuntimeSlice<uint8>): [int, GoError | undefined] {
            windows.push(target);
            const count = Math.min(2, 5 - offset, target.length);
            for (let index = 0; index < count; index++) target.set(index, ++offset);
            return [integerFromHost(count), offset === 5 ? failure : undefined];
          }
          Close(): GoError | undefined {
            closes++;
            return ioState.ErrUnexpectedEOF;
          }
        }
        const fs = new TestFS();
        fs.Open = () => [new OpenFile(), undefined];
        const [result, error] = direct
          ? IoFsReadFileDirect(fs, name, ioState.EOF, () => undefined)
          : ReadFile(fs, name);
        assert.equal(stats, 1);
        assert.equal(closes, 1);
        assert.equal(error, failure === ioState.EOF ? undefined : failure);
        assert.deepEqual(sliceValues(result), [1, 2, 3, 4, 5]);
        assert.equal(windows[0]?.length, Number(size ?? 0n) + 1);
        if (size === 5n) {
          assert.deepEqual(windows.map((window) => window.length), [6, 4, 2]);
          result.set(4, 88);
          assert.equal(windows[2]?.get(0), 88);
        }
      }
    }
  }
});

test("filesystem functions read, stat, sort, and walk", () => {
  const fileSystem = new TestFS();
  const [content, readFailure] = ReadFile(fileSystem, GoString.fromText("a.txt"));
  assert.equal(readFailure, undefined);
  assert.equal(new TextDecoder().decode(bytes(content)), "hello");

  const [information, statFailure] = Stat(fileSystem, GoString.fromText("a.txt"));
  assert.equal(statFailure, undefined);
  assert.equal(information?.Size(), 5n);
  assert.equal((FileInfoToDirEntry(information)?.Name())?.text(), "a.txt");

  const [entries, directoryFailure] = ReadDir(fileSystem, GoString.fromText("."));
  assert.equal(directoryFailure, undefined);
  assert.deepEqual(
    sliceValues(entries).map((entry) => entry?.Name().text()),
    ["a.txt", "dir"],
  );

  const visited: string[] = [];
  const walkFailure = WalkDir(fileSystem, GoString.fromText("."), (path) => {
    visited.push(path.text());
    return undefined;
  });
  assert.equal(walkFailure, undefined);
  assert.deepEqual(visited, [".", "a.txt", "dir", "dir/z.txt"]);
});

test("FileMode and PathError preserve selected behavior", () => {
  assert.equal(ModeDir.IsDir(), true);
  assert.equal(new FileMode(0o644).IsRegular(), true);
  const pathFailure = new PathError(GoString.fromText("open"), GoString.fromText("missing"), ioState.EOF);
  assert.equal((pathFailure.Error())?.text(), "open missing: EOF");
  assert.equal(Is(pathFailure, ioState.EOF), true);
});
