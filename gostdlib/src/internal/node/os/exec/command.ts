import type { SpawnOptions } from "node:child_process";
import { Child } from "./child.js";
import { Input, Output } from "./pipes.js";
import { state as execState, ExitError } from "../../../../os/exec.js";
import type { GoError } from "@gotots/runtime/interface-value.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { gostring, uint8 } from "@gotots/gostdlib/internal/scalars.js";
import { toHostString } from "../../../portable/utf8/codec.js";
import { hostInteger, integerFromHost } from "../../../host-integer.js";
import {
  state as ioState,
} from "../../../../io.js";
import type { Reader, Writer } from "../../../../io.js";
import type { SysProcAttr } from "../../../../syscall.js";
import { Duration, Now } from "../../../../time.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import { type Context, state as contextState } from "../../../../context.js";
import { bindSignalHandler, markFinished } from "../process.js";
import {
  File,
  Process,
  ProcessState,
} from "../../../../os.js";
import { ProviderError } from "../../../runtime/error.js";
import {
  byteSlice,
  sliceValues,
} from "../../../runtime/slice.js";
import { ProviderInterfaceValue } from "../../../portable/io/value.js";

const emptyOutput = RuntimeSlice.nil<uint8>();
interface CommandContextState {
  readonly parent: Context;
  readonly cancel: () => GoError | undefined;
}

const contexts = new WeakMap<CommandValue, CommandContextState>();

export function bindCommandContext(command: CommandValue, parent: Context | undefined): void {
  if (parent === undefined) {
    return GoPanic.raiseRuntime("nil Context");
  }
  const cancel = (): GoError | undefined => Process.Kill(command.Process);
  command.Cancel = cancel;
  contexts.set(command, { parent, cancel });
}

export function assignCommandState(target: CommandValue, source: CommandValue): void {
  const state = contexts.get(source);
  if (state === undefined) {
    contexts.delete(target);
  } else {
    contexts.set(target, state);
  }
}

export interface CommandValue {
  Path: gostring;
  Args: RuntimeSlice<gostring>;
  Env: RuntimeSlice<gostring>;
  Dir: gostring;
  Stdin: Reader | undefined;
  Stdout: Writer | undefined;
  Stderr: Writer | undefined;
  ExtraFiles: RuntimeSlice<File | undefined>;
  SysProcAttr: SysProcAttr | undefined;
  Process: Process | undefined;
  ProcessState: ProcessState | undefined;
  Err: GoError | undefined;
  Cancel: (() => GoError | undefined) | undefined;
  WaitDelay: Duration;
}

export function commandOutput(
  receiver: CommandValue | undefined,
): [RuntimeSlice<uint8>, GoError | undefined] {
  if (receiver === undefined) {
    return [emptyOutput, ProviderError.fromText("exec: nil Cmd")];
  }
  if (receiver.Stdout !== undefined) {
    return [emptyOutput, ProviderError.fromText("exec: Stdout already set")];
  }
  const stdout = new CaptureWriter();
  receiver.Stdout = stdout;
  const stderr = receiver.Stderr === undefined ? new CaptureWriter() : undefined;
  if (stderr !== undefined) {
    receiver.Stderr = stderr;
  }
  const error = start(receiver) ?? wait(receiver);
  if (error instanceof ExitError && stderr !== undefined) {
    error.Stderr = stderr.Bytes();
  }
  return [stdout.Bytes(), error];
}

interface Execution {
  readonly child: Child;
  writeError: GoError | undefined;
}

const executions = new WeakMap<CommandValue, Execution>();

export function start(receiver: CommandValue): GoError | undefined {
  if (receiver.Process !== undefined) {
    return ProviderError.fromText("exec: already started");
  }
  if (receiver.Err !== undefined) {
    return receiver.Err;
  }
  const context = contexts.get(receiver);
  if (context === undefined && receiver.Cancel !== undefined) {
    return ProviderError.fromText("exec: command with a non-nil Cancel was not created with CommandContext");
  }
  const canceled = context?.parent.Err();
  if (canceled !== undefined) {
    return canceled;
  }
  const attributeError = validateAttributes(receiver.SysProcAttr);
  if (attributeError !== undefined) {
    return attributeError;
  }

  const options = spawnOptions(receiver);
  const [input, inputError] = readStandardInput(receiver.Stdin instanceof Input ? undefined : receiver.Stdin);
  if (inputError !== undefined) {
    return inputError;
  }
  if (context !== undefined) {
    const failure = context.parent.Err();
    if (failure !== undefined) {
      return failure;
    }
    const [deadline, limited] = context.parent.Deadline();
    if (limited && receiver.Cancel !== undefined) {
      if (receiver.Cancel !== context.cancel) {
        return ProviderError.fromText("exec: synchronous host cannot invoke a custom Cancel during child execution");
      }
      const remaining = deadline.Sub(Now()).Nanoseconds();
      if (remaining <= 0n) {
        return contextState.DeadlineExceeded;
      }
      options.timeout = Number((remaining + 999_999n) / 1_000_000n);
      options.killSignal = "SIGKILL";
    }
  }
  const child = new Child((stream, content) => {
    const writer = stream === "stdout" ? receiver.Stdout : receiver.Stderr;
    if (writer && execution.writeError === undefined) {
      const [written, failure] = writer.Write(byteSlice(content));
      execution.writeError = failure ?? (written === BigInt(content.length) ? undefined : ioState.ErrShortWrite);
    }
  });
  const execution: Execution = { child, writeError: undefined };
  const delay = receiver.WaitDelay.Nanoseconds();
  const result = child.request({
    kind: "start",
    launch: {
      path: toHostString(receiver.Path),
      args: sliceValues(receiver.Args).slice(1).map(toHostString),
      options,
      input: receiver.Stdin instanceof Input ? "pipe" : input,
      output: receiver.Stdout instanceof Output ? "pipe" : receiver.Stdout ? "capture" : "ignore",
      waitDelay: delay > 0n ? Number((delay + 999_999n) / 1_000_000n) : 0,
    },
  });
  if (typeof result !== "number") {
    child.close();
    if (result instanceof Error) {
      return ProviderError.fromText(result.message);
    }
    throw new Error("invalid child process identifier");
  }
  receiver.Process = new Process(integerFromHost(result));
  bindSignalHandler(receiver.Process, (number) => {
    const reply = child.request({ kind: "signal", number });
    return reply instanceof Error ? ProviderError.fromText(reply.message) : undefined;
  });
  if (receiver.Stdin instanceof Input) {
    receiver.Stdin.child = child;
  }
  if (receiver.Stdout instanceof Output) {
    receiver.Stdout.child = child;
  }
  executions.set(receiver, execution);
  return undefined;
}

export function wait(receiver: CommandValue): GoError | undefined {
  const execution = executions.get(receiver);
  if (receiver.Process === undefined) {
    return ProviderError.fromText("exec: not started");
  }
  if (execution === undefined) {
    return ProviderError.fromText("exec: Wait was already called");
  }
  executions.delete(receiver);
  const { child } = execution;
  try {
    const result = child.request({ kind: "wait" });
    if (result instanceof Error) {
      return ProviderError.fromText(result.message);
    }
    if (typeof result !== "number") {
      throw new Error("invalid process exit status");
    }
    receiver.ProcessState = new ProcessState(integerFromHost(result));
    if (result !== 0) {
      return new ExitError(receiver.ProcessState, emptyOutput);
    }
    return execution.writeError ?? (child.delayed ? execState.ErrWaitDelay : undefined);
  } finally {
    markFinished(receiver.Process);
    child.close();
  }
}

function spawnOptions(command: CommandValue): SpawnOptions {
  const options: SpawnOptions = {
    argv0: toHostString(command.Args.length === 0 ? command.Path : command.Args.get(0)),
  };
  if (command.Dir.text().length > 0) {
    options.cwd = toHostString(command.Dir);
  }
  if (!command.Env.isNil()) {
    options.env = environment(sliceValues(command.Env).map(toHostString));
  }
  if (command.SysProcAttr?.Credential !== undefined) {
    options.uid = command.SysProcAttr.Credential.Uid;
    options.gid = command.SysProcAttr.Credential.Gid;
  }
  const stdio: Array<"ignore" | "pipe" | number> = [
    command.Stdin ? "pipe" : "ignore",
    command.Stdout ? "pipe" : "ignore",
    command.Stderr ? "pipe" : "ignore",
  ];
  for (const file of sliceValues(command.ExtraFiles)) {
    stdio.push(file === undefined ? "ignore" : hostInteger(File.Fd(file)));
  }
  options.stdio = stdio;
  return options;
}

function environment(entries: readonly string[]): NodeJS.ProcessEnv {
  const result: NodeJS.ProcessEnv = {};
  for (const entry of entries) {
    const separator = entry.indexOf("=");
    if (separator < 0) {
      continue;
    }
    result[entry.slice(0, separator)] = entry.slice(separator + 1);
  }
  return result;
}

function validateAttributes(
  attributes: SysProcAttr | undefined,
): GoError | undefined {
  if (attributes === undefined) {
    return undefined;
  }
  if (
    attributes.Chroot.text().length > 0
    || attributes.Ptrace
    || attributes.Setsid
    || attributes.Setpgid
    || attributes.Setctty
    || attributes.Noctty
    || attributes.Foreground
    || attributes.Pgid !== 0n
    || attributes.Pdeathsig.value !== 0n
    || attributes.Cloneflags !== 0n
    || attributes.Unshareflags !== 0n
    || !attributes.UidMappings.isNil()
    || !attributes.GidMappings.isNil()
    || attributes.GidMappingsEnableSetgroups
    || !attributes.AmbientCaps.isNil()
    || attributes.NoNewPrivs
    || attributes.UseLandlock
    || attributes.UseCgroupFD
    || attributes.CgroupFD !== 0n
    || attributes.PidFD !== undefined
    || (
      attributes.Credential !== undefined
      && !attributes.Credential.Groups.isNil()
    )
  ) {
    return ProviderError.fromText("exec: SysProcAttr is not supported by Node");
  }
  return undefined;
}

const captureWriterType = Object.freeze({ comparable: true });

class CaptureWriter extends ProviderInterfaceValue implements Writer {
  readonly #content: number[] = [];

  constructor() {
    super(captureWriterType);
  }

  Write(buffer: RuntimeSlice<uint8>): [bigint, GoError | undefined] {
    for (let index = 0; index < buffer.length; index++) {
      this.#content.push(buffer.get(index));
    }
    return [integerFromHost(buffer.length), undefined];
  }

  Bytes(): RuntimeSlice<uint8> {
    return byteSlice(this.#content);
  }
}

function readStandardInput(
  reader: Reader | undefined,
): [Uint8Array | undefined, GoError | undefined] {
  if (reader === undefined) {
    return [undefined, undefined];
  }
  const chunks: number[] = [];
  let emptyReads = 0;
  while (true) {
    const buffer = RuntimeSlice.make<uint8>(32 * 1024, null, 0);
    const [goCount, error] = reader.Read(buffer);
    const count = hostInteger(goCount);
    for (let index = 0; index < count; index += 1) {
      chunks.push(buffer.get(index));
    }
    if (error !== undefined) {
      return error === ioState.EOF
        ? [Uint8Array.from(chunks), undefined]
        : [undefined, error];
    }
    if (count === 0) {
      emptyReads += 1;
      if (emptyReads >= 100) {
        return [
          undefined,
          ProviderError.fromText("exec: Stdin returned no data"),
        ];
      }
    } else {
      emptyReads = 0;
    }
  }
}
