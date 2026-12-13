import type {
  GoError,
  GoInterfaceValue,
} from "@gotots/runtime/interface-value.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type {
  bool,
  gostring,
  int,
  uintptr,
  uint8,
} from "@gotots/gostdlib/internal/scalars.js";
import { deadlineExceeded } from "./internal/portable/errors/sentinel.js";
import { signalName } from "./internal/node/syscall/signal.js";
import { fromHostString } from "./internal/portable/utf8/codec.js";
import { integerFromHost } from "./internal/host-integer.js";
import type {
  DirEntry,
  FS,
  FileInfo,
} from "./io/fs.js";
import { changeMode, makeDirectory, makeTemporaryDirectory } from "./internal/node/os/directory.js";
import { FileMode } from "./io/fs.js";
export { ModeSymlink, PathError } from "./io/fs.js";
import type { Time } from "./time.js";
import {
  changeTimes,
  create,
  directoryFileSystem,
  lstat,
  makeDirectories,
  open,
  readDirectory,
  remove,
  removeAll,
  stat,
} from "./internal/node/os/filesystem.js";
import {
  executable,
  environment,
  processArguments,
  temporaryDirectory,
  userCacheDirectory,
  workingDirectory,
} from "./internal/node/os/environment.js";
import {
  attachFileDescriptor,
  attachStandardFileDescriptor,
  closeFile,
  fileDescriptor,
  readFile,
  writeFile,
  writeFileString,
} from "./internal/node/os/file.js";
import {
  exitProcess,
  getProcessID,
  signalProcess,
} from "./internal/node/os/process.js";
import { isNotExistError } from "./internal/node/os/error.js";
import { SIGINT, Signal as SyscallSignal } from "./syscall.js";
import { constants as nodeFileConstants } from "node:fs";

export const O_APPEND: int = integerFromHost(nodeFileConstants.O_APPEND);
export const O_CREATE: int = integerFromHost(nodeFileConstants.O_CREAT);
export const O_TRUNC: int = integerFromHost(nodeFileConstants.O_TRUNC);
export const O_WRONLY: int = integerFromHost(nodeFileConstants.O_WRONLY);

export interface Signal extends GoInterfaceValue {
  Signal(): void;
  String(): gostring;
}

export class File {
  static Close(receiver: File | undefined): GoError | undefined {
    return closeFile(receiver);
  }

  static Fd(receiver: File | undefined): uintptr {
    return fileDescriptor(receiver);
  }

  static Read(
    receiver: File | undefined,
    buffer: RuntimeSlice<uint8>,
  ): [int, GoError | undefined] {
    return readFile(receiver, buffer);
  }

  static Write(
    receiver: File | undefined,
    buffer: RuntimeSlice<uint8>,
  ): [int, GoError | undefined] {
    return writeFile(receiver, buffer);
  }

  static WriteString(
    receiver: File | undefined,
    text: gostring,
  ): [int, GoError | undefined] {
    return writeFileString(receiver, text);
  }
}

export class Process {
  constructor(public Pid: int = 0n) {}

  static Kill(receiver: Process | undefined): GoError | undefined {
    return signalProcess(receiver, new SyscallSignal(9n));
  }

  static Signal(
    receiver: Process | undefined,
    signal: Signal | undefined,
  ): GoError | undefined {
    return signalProcess(receiver, signal instanceof SyscallSignal ? signal : undefined);
  }
}

export class ProcessState {
  constructor(private status: int = 0n) {}

  static $assign(target: ProcessState, source: ProcessState): void {
    target.status = source.status;
  }

  static $copy(source: ProcessState): ProcessState {
    return new ProcessState(source.status);
  }

  static ExitCode(receiver: ProcessState | undefined): int {
    return receiver && receiver.status >= 0n ? receiver.status : -1n;
  }

  static String(receiver: ProcessState | undefined): gostring {
    if (receiver === undefined) {
      return fromHostString("<nil>");
    }
    const status = receiver.status;
    return fromHostString(status < 0n ? "signal: " + signalName(Number(-status)) : "exit status " + status);
  }
}

export function Chtimes(
  name: gostring,
  accessTime: Time,
  modificationTime: Time,
): GoError | undefined {
  return changeTimes(name, accessTime, modificationTime);
}

export function Create(
  name: gostring,
): [File | undefined, GoError | undefined] {
  return create(name, newFile);
}

export function DirFS(directory: gostring): FS | undefined {
  return directoryFileSystem(directory);
}

export function Executable(): [gostring, GoError | undefined] {
  return executable();
}

export function Exit(code: int): void {
  exitProcess(code);
}

export function FindProcess(
  pid: int,
): [Process | undefined, GoError | undefined] {
  return [new Process(pid), undefined];
}

export function Getenv(name: gostring): gostring {
  return environment(name)[0];
}

export function LookupEnv(name: gostring): [gostring, bool] {
  return environment(name);
}

export function IsPathSeparator(character: uint8): bool {
  return character === 47;
}

export function Getpid(): int {
  return getProcessID();
}

export function Getwd(): [gostring, GoError | undefined] {
  return workingDirectory();
}

export function IsNotExist(error: GoError | undefined): bool {
  return isNotExistError(error);
}

export function Lstat(
  name: gostring,
): [FileInfo | undefined, GoError | undefined] {
  return lstat(name);
}

export function Mkdir(path: gostring, permissions: FileMode): GoError | undefined {
  return makeDirectory(path, permissions);
}

export function MkdirTemp(dir: gostring, pattern: gostring): [gostring, GoError | undefined] {
  return makeTemporaryDirectory(dir, pattern);
}

export function Chmod(path: gostring, permissions: FileMode): GoError | undefined {
  return changeMode(path, permissions);
}

export function MkdirAll(
  path: gostring,
  permissions: FileMode,
): GoError | undefined {
  return makeDirectories(path, permissions);
}

export function OpenFile(
  name: gostring,
  flags: int,
  permissions: FileMode,
): [File | undefined, GoError | undefined] {
  return open(name, flags, permissions, newFile);
}

export function Open(name: gostring): [File | undefined, GoError | undefined] {
  return OpenFile(name, 0n, new FileMode(0));
}

export function Remove(name: gostring): GoError | undefined {
  return remove(name);
}

export function RemoveAll(path: gostring): GoError | undefined {
  return removeAll(path);
}

export function ReadDir(
  name: gostring,
): [RuntimeSlice<DirEntry | undefined>, GoError | undefined] {
  return readDirectory(name);
}

export function Stat(
  name: gostring,
): [FileInfo | undefined, GoError | undefined] {
  return stat(name);
}

export function TempDir(): gostring {
  return temporaryDirectory();
}

export function UserCacheDir(): [gostring, GoError | undefined] {
  return userCacheDirectory();
}

export const state: {
  Args: RuntimeSlice<gostring>;
  ErrDeadlineExceeded: GoError;
  Interrupt: Signal | undefined;
  Stderr: File | undefined;
  Stdin: File | undefined;
  Stdout: File | undefined;
} = {
  ErrDeadlineExceeded: deadlineExceeded,
  Args: RuntimeSlice.literal(Array.from(processArguments())),
  Interrupt: SIGINT,
  Stderr: newStandardFile(2, "/dev/stderr"),
  Stdin: newStandardFile(0, "/dev/stdin"),
  Stdout: newStandardFile(1, "/dev/stdout"),
};

function newFile(descriptor: number, name: string): File {
  const file = new File();
  attachFileDescriptor(file, descriptor, name);
  return file;
}

function newStandardFile(descriptor: number, name: string): File {
  const file = new File();
  attachStandardFileDescriptor(file, descriptor, name);
  return file;
}
