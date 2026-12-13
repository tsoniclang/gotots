import { GoString } from "@gotots/runtime/string-value.js";
import { GoErrorMethodToken, GoInterfaceValue, type GoError } from "@gotots/runtime/interface-value.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { gostring, uint8 } from "@gotots/gostdlib/internal/scalars.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { ReadCloser, WriteCloser } from "../io.js";
import { ProviderError } from "../internal/runtime/error.js";
import { commandPath, notFound, relativePath } from "../internal/node/os/exec/lookup.js";
import { stdinPipe, stdoutPipe } from "../internal/node/os/exec/pipes.js";
import type { Reader, Writer } from "../io.js";
import type { SysProcAttr } from "../syscall.js";
import { Duration } from "../time.js";
import {
  File,
  Process,
  ProcessState,
} from "../os.js";
import type { Context } from "../context.js";
import { bindCommandContext, commandOutput, start, wait } from "../internal/node/os/exec/command.js";
import {
  sliceValues,
} from "../internal/runtime/slice.js";

export const state: { ErrWaitDelay: GoError; ErrNotFound: GoError; ErrDot: GoError } = {
  ErrNotFound: notFound,
  ErrDot: relativePath,
  ErrWaitDelay: ProviderError.fromText("exec: WaitDelay expired before I/O complete"),
};

export class ExitError extends GoInterfaceValue implements GoError {
  static readonly comparable = true;
  readonly $go$type = ExitError;
  readonly $go$methods: ReadonlySet<object> = new Set([GoErrorMethodToken]);
  readonly $go$formatString = false;

  constructor(
    public ProcessState: ProcessState | undefined = undefined,
    public Stderr: RuntimeSlice<uint8> = RuntimeSlice.nil<uint8>(),
  ) {
    super();
  }

  static $copy(source: ExitError): ExitError {
    return new ExitError(source.ProcessState, source.Stderr);
  }

  static $assign(target: ExitError, source: ExitError): void {
    target.ProcessState = source.ProcessState;
    target.Stderr = source.Stderr;
  }

  Error(): gostring {
    return ExitError.Error(this);
  }

  static Error(receiver: ExitError | undefined): gostring {
    const failure = receiver ?? GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
    return ProcessState.String(failure.ProcessState);
  }

  $go$implements(contract: readonly object[]): boolean {
    return contract.every((token) => this.$go$methods.has(token));
  }

  $go$equal(other: GoInterfaceValue): boolean {
    return this === other;
  }

  $go$hash(): number {
    return 0;
  }

  $go$format(verb: string, _flags: string, _precision: number | undefined): string {
    if (verb === "T") {
      return "*exec.ExitError";
    }
    const message = this.Error().text();
    return verb === "q" ? JSON.stringify(message) : message;
  }
}

function required(receiver: Cmd | undefined): Cmd {
  return receiver ?? GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
}

export class Cmd {
  Path: gostring = GoString.empty;
  Args: RuntimeSlice<gostring> = RuntimeSlice.nil<gostring>();
  Env: RuntimeSlice<gostring> = RuntimeSlice.nil<gostring>();
  Dir: gostring = GoString.empty;
  Stdin: Reader | undefined = undefined;
  Stdout: Writer | undefined = undefined;
  Stderr: Writer | undefined = undefined;
  ExtraFiles: RuntimeSlice<File | undefined> = RuntimeSlice.nil<File | undefined>();
  SysProcAttr: SysProcAttr | undefined = undefined;
  Process: Process | undefined = undefined;
  ProcessState: ProcessState | undefined = undefined;
  Err: GoError | undefined = undefined;
  Cancel: (() => GoError | undefined) | undefined = undefined;
  WaitDelay: Duration = new Duration(0n);

  static String(receiver: Cmd | undefined): gostring {
    const command = required(receiver);
    const args = sliceValues(command.Args).map((arg) => arg.text());
    if (command.Err === undefined) args[0] = command.Path.text();
    return GoString.fromText(args.join(" "));
  }

  static StdinPipe(receiver: Cmd | undefined): [WriteCloser | undefined, GoError | undefined] {
    return stdinPipe(required(receiver));
  }

  static StdoutPipe(receiver: Cmd | undefined): [ReadCloser | undefined, GoError | undefined] {
    return stdoutPipe(required(receiver));
  }

  static Start(receiver: Cmd | undefined): GoError | undefined {
    return start(required(receiver));
  }

  static Wait(receiver: Cmd | undefined): GoError | undefined {
    return wait(required(receiver));
  }

  static Output(
    receiver: Cmd | undefined,
  ): [RuntimeSlice<uint8>, GoError | undefined] {
    return commandOutput(receiver);
  }
}

export function CommandContext(
  context: Context | undefined,
  name: gostring,
  arg: RuntimeSlice<gostring>,
): Cmd {
  const command = Command(name, arg);
  bindCommandContext(command, context);
  return command;
}

export function Command(
  name: gostring,
  arg: RuntimeSlice<gostring>,
): Cmd {
  const command = new Cmd();
  [command.Path, command.Err] = commandPath(name);
  command.Args = RuntimeSlice.literal([name, ...sliceValues(arg)]);
  return command;
}
