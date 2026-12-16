import { GoString } from "@gotots/runtime/string-value.js";
import { fromHostString, toHostString } from "../src/internal/portable/utf8/codec.js";
import { readDirectoryString } from "../src/internal/node/os/directory-string.js";
import assert from "node:assert/strict";
import {
  mkdtempSync,
  readFileSync,
  rmSync,
  statSync,
  utimesSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import { hostInteger } from "../src/internal/host-integer.js";
import { FileMode } from "../src/io/fs.js";
import { state as ioState } from "../src/io.js";
import {
  Chmod,
  Chtimes,
  Create,
  DirFS,
  File,
  IsNotExist,
  IsPathSeparator,
  LookupEnv,
  Lstat,
  Mkdir,
  MkdirAll,
  MkdirTemp,
  Open,
  OpenFile,
  Remove,
  RemoveAll,
  Stat,
  TempDir,
} from "../src/os.js";
import { sliceValues } from "../src/internal/runtime/slice.js";
import { UnixMilli } from "../src/time.js";

test("immutable directory reads preserve raw names, contents, failures and fresh opens", () => {
  const folder = mkdtempSync(join(tmpdir(), "gotots-é-"));
  try {
    const root = fromHostString(folder);
    const diskName = Buffer.concat([Buffer.from(folder + "/"), Buffer.of(0xfe)]);
    const name = GoString.fromText("\xfe");
    const bytes = Buffer.from(Array.from({ length: 256 }, (_, index) => index));
    writeFileSync(diskName, bytes);
    const first = readDirectoryString(root, name);
    assert.equal(first?.text(), bytes.toString("latin1"));
    writeFileSync(diskName, "");
    assert.equal(readDirectoryString(root, name)?.text(), "");
    assert.equal(first?.text(), bytes.toString("latin1"));
    for (const bad of ["missing", ".", "", "/x", "../x", "./\xfe", "x/../\xfe", "x//y", "\0"]) {
      assert.equal(readDirectoryString(root, GoString.fromText(bad)), undefined, bad);
    }
  } finally {
    rmSync(folder, { recursive: true, force: true });
  }
});

test("Linux environment presence and path separation", () => {
  const name = "GOTOTS_PRESENCE_" + process.pid;
  const key = fromHostString(name);
  assert.deepEqual(LookupEnv(key), [GoString.empty, false]);
  process.env[name] = "";
  try {
    assert.deepEqual(LookupEnv(key), [GoString.empty, true]);
    assert.equal(IsPathSeparator(47), true);
    assert.equal(IsPathSeparator(92), false);
  } finally {
    delete process.env[name];
  }
});

test("Linux temporary directories use a private exclusive leaf in the selected parent", () => {
  const root = mkdtempSync(join(tmpdir(), "gotots-parent-"));
  try {
    const parent = fromHostString(root + "/");
    const [leaf, failure] = MkdirTemp(parent, fromHostString("prefix*-*.test"));
    assert.equal(failure, undefined);
    assert.match(leaf.text().slice(root.length), /^\/prefix\*-\d+\.test$/);
    assert.equal(Stat(leaf)[0]?.Mode().value, 0x8000_0000 + 0o700);
    assert.ok(Mkdir(leaf, new FileMode(0o755)));
    assert.equal(Chmod(leaf, new FileMode(0o750)), undefined);
    assert.equal(Stat(leaf)[0]?.Mode().value, 0x8000_0000 + 0o750);
    const missing = fromHostString(root + "/missing");
    assert.ok(IsNotExist(Mkdir(fromHostString(root + "/missing/sub"), new FileMode(0o700))));
    assert.ok(IsNotExist(MkdirTemp(missing, GoString.empty)[1]));
    assert.ok(IsNotExist(Chmod(missing, new FileMode(0o700))));
    assert.equal(MkdirTemp(parent, fromHostString("bad/*"))[1]?.Error().text(),
      "mkdirtemp bad/*: pattern contains path separator");
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});

test("Stat and Lstat preserve ordered file timestamps within one millisecond", () => {
  const root = mkdtempSync(join(tmpdir(), "gotots-mtime-"));
  try {
    const path = fromHostString(root);
    utimesSync(root, 1_700_000_000, 1_700_000_000.00025);
    const earlier = statSync(root, { bigint: true }).mtimeNs;
    const [initial, statError] = Stat(path);
    assert.equal(statError, undefined);
    assert.ok(initial !== undefined);
    utimesSync(root, 1_700_000_000, 1_700_000_000.00075);
    const later = statSync(root, { bigint: true }).mtimeNs;
    const [updated, lstatError] = Lstat(path);
    assert.equal(lstatError, undefined);
    assert.ok(updated !== undefined);
    assert.ok(earlier < later);
    assert.equal(initial.ModTime().UnixNano(), earlier);
    assert.equal(updated.ModTime().UnixNano(), later);
    assert.equal(initial.ModTime().UnixMilli(), updated.ModTime().UnixMilli());
    assert.ok(updated.ModTime().After(initial.ModTime()));
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});

test("os filesystem operations preserve Go result tuples and file state", () => {
  const root = mkdtempSync(join(tmpdir(), "gotots-os-"));
  try {
    const nested = join(root, "nested", "directory");
    assert.equal(MkdirAll(fromHostString(nested), new FileMode(0o755)), undefined);

    const path = join(nested, "sample.txt");
    const [created, createError] = Create(fromHostString(path));
    assert.equal(createError, undefined);
    assert.ok(created !== undefined);
    assert.deepEqual(File.WriteString(created, GoString.fromText("hello")), [5n, undefined]);
    assert.equal(File.Close(created), undefined);
    assert.notEqual(File.Close(created), undefined);
    assert.equal(readFileSync(path, "utf8"), "hello");

    const [opened, openError] = OpenFile(fromHostString(path), 0n, new FileMode(0));
    assert.equal(openError, undefined);
    assert.ok(opened !== undefined);
    const buffer = RuntimeSlice.make<number>(8, null, 0);
    const [count, readError] = File.Read(opened, buffer);
    assert.equal(readError, undefined);
    assert.equal(count, 5n);
    assert.deepEqual(sliceValues(buffer).slice(0, hostInteger(count)), [
      104,
      101,
      108,
      108,
      111,
    ]);
    assert.deepEqual(File.Read(opened, buffer), [0n, ioState.EOF]);
    assert.equal(File.Close(opened), undefined);

    const [openedSimply, simpleOpenError] = Open(fromHostString(path));
    assert.equal(simpleOpenError, undefined);
    assert.ok(openedSimply !== undefined);
    assert.deepEqual(File.Read(openedSimply, buffer), [5n, undefined]);
    assert.equal(File.Close(openedSimply), undefined);
    assert.equal(IsNotExist(Open(fromHostString(join(root, "missing")))[1]), true);

    const [information, statError] = Stat(fromHostString(path));
    assert.equal(statError, undefined);
    assert.equal((information?.Name())?.text(), "sample.txt");
    assert.equal(information?.Size(), 5n);
    assert.equal(information?.IsDir(), false);

    const timestamp = UnixMilli(1_700_000_000_000n);
    assert.equal(Chtimes(fromHostString(path), timestamp, timestamp), undefined);

    const fileSystem = DirFS(fromHostString(root));
    assert.ok(fileSystem !== undefined);
    const [fsFile, fsError] = fileSystem.Open(GoString.fromText("nested/directory/sample.txt"));
    assert.equal(fsError, undefined);
    assert.ok(fsFile !== undefined);
    assert.equal(fsFile.Stat()[0]?.Size(), 5n);
    assert.equal(fsFile.Close(), undefined);
    assert.notEqual(fileSystem.Open(GoString.fromText("./nested"))[1], undefined);

    assert.equal(Remove(fromHostString(path)), undefined);
    const missingError = Remove(fromHostString(path));
    assert.equal(IsNotExist(missingError), true);
    assert.equal(RemoveAll(fromHostString(join(root, "nested"))), undefined);
    assert.equal(toHostString(TempDir()), tmpdir());
  } finally {
    rmSync(root, {
      force: true,
      recursive: true,
    });
  }
});

test("os File.WriteString preserves exact Go string bytes", () => {
  const root = mkdtempSync(join(tmpdir(), "gotots-os-bytes-"));
  try {
    const path = join(root, "bytes.bin");
    const [created, createError] = Create(fromHostString(path));
    assert.equal(createError, undefined);
    assert.ok(created !== undefined);

    const expected = Buffer.from([
      0xe2, 0x80, 0x9c,
      0xc3, 0xa9,
      0xf0, 0x9f, 0x99, 0x82,
      0x00, 0xff,
    ]);
    const goString = expected.toString("latin1");
    assert.deepEqual(File.WriteString(created, GoString.fromText(goString)), [11n, undefined]);
    assert.equal(File.Close(created), undefined);
    assert.deepEqual(readFileSync(path), expected);
  } finally {
    rmSync(root, {
      force: true,
      recursive: true,
    });
  }
});
