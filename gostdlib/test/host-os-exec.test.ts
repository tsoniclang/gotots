import { GoString } from "@gotots/runtime/string-value.js";
import { fromHostString } from "../src/internal/portable/utf8/codec.js";
import assert from "node:assert/strict";
import { relative } from "node:path";
import test from "node:test";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import {
  Cmd,
  state as execState,
  Command,
  CommandContext,
} from "../src/os/exec.js";
import { Background, WithCancel, WithTimeout } from "../src/context.js";
import { Process, ProcessState } from "../src/os.js";
import { state as io } from "../src/io.js";
import { ExitError } from "../src/os/exec.js";
import { OsExecCmdOperations } from "../src/internal/facets/named-os-exec.js";
import { sliceValues } from "../src/internal/runtime/slice.js";
import { Duration } from "../src/time.js";
import { SysProcAttr } from "../src/syscall.js";

test("command resolution precedes formatting, environment changes and child launch", () => {
  const original = process.env.PATH;
  try {
    process.env.PATH = "/bin";
    const command = Command(fromHostString("sh"), RuntimeSlice.literal([
      fromHostString("-c"), fromHostString('printf "%s" "$0"'),
    ]));
    process.env.PATH = "";
    assert.equal(command.Path.text(), "/bin/sh");
    assert.equal(command.Args.get(0).text(), "sh");
    assert.equal(Cmd.String(command).text(), '/bin/sh -c printf "%s" "$0"');
    command.Args.set(0, fromHostString("alternate"));
    const [output, failure] = Cmd.Output(command);
    assert.equal(failure, undefined);
    assert.equal(Buffer.from(sliceValues(output)).toString(), "alternate");
    const missing = Command(fromHostString("sh"), RuntimeSlice.literal([fromHostString("-i")]));
    assert.equal(Cmd.String(missing).text(), "sh -i");
    assert.equal(missing.Err?.Error().text(), 'exec: "sh": ' + execState.ErrNotFound.Error().text());
    process.env.PATH = "/bin";
    assert.equal(Cmd.Start(missing), missing.Err);
    process.env.PATH = relative(process.cwd(), "/bin") || ".";
    const local = Command(fromHostString("sh"), RuntimeSlice.nil());
    assert.equal(local.Err?.Error().text(), 'exec: "sh": ' + execState.ErrDot.Error().text());
    assert.equal(Cmd.String(local).text(), "sh");
    assert.equal(Cmd.Start(local), local.Err);
    const absolute = Command(fromHostString("/bin/sh"), RuntimeSlice.nil());
    assert.equal(absolute.Err, undefined);
    absolute.Args = RuntimeSlice.nil();
    assert.equal(Cmd.String(absolute).text(), "/bin/sh");
  } finally {
    if (original === undefined) delete process.env.PATH;
    else process.env.PATH = original;
  }
});

test("Cmd live pipes deliver bytes before EOF and obey start and wait ownership", () => {
  const command = Command(fromHostString("/bin/cat"), RuntimeSlice.nil());
  const [input, inputError] = Cmd.StdinPipe(command);
  const [output, outputError] = Cmd.StdoutPipe(command);
  assert.equal(inputError, undefined);
  assert.equal(outputError, undefined);
  assert.ok(input && output);
  assert.ok(Cmd.StdinPipe(command)[1]);
  assert.ok(Cmd.StdoutPipe(command)[1]);
  assert.ok(Cmd.Wait(command));
  assert.equal(Cmd.Start(command), undefined);
  try {
    assert.ok(Cmd.Start(command));
    assert.deepEqual(input.Write(RuntimeSlice.literal([0, 0xff, 0x41])), [3n, undefined]);
    const storage = RuntimeSlice.make(16, null, 0);
    assert.deepEqual(output.Read(storage), [3n, undefined]);
    assert.deepEqual(sliceValues(storage).slice(0, 3), [0, 255, 65]);
    assert.equal(command.ProcessState, undefined);
    assert.equal(input.Close(), undefined);
    assert.deepEqual(output.Read(storage), [0n, io.EOF]);
    assert.equal(Cmd.Wait(command), undefined);
    assert.equal(ProcessState.ExitCode(command.ProcessState), 0n);
    assert.ok(Cmd.Wait(command));
    assert.ok(input.Write(RuntimeSlice.literal([0]))[1]);
  } finally {
    if (command.ProcessState === undefined) {
      Process.Kill(command.Process);
      Cmd.Wait(command);
    }
  }
});

test("Cmd reports a real exit rather than a launch failure after killing a child", () => {
  const missing = Command(fromHostString("/definitely/missing"), RuntimeSlice.nil());
  assert.ok(Cmd.Start(missing));
  assert.equal(missing.Process, undefined);
  assert.equal(missing.ProcessState, undefined);
  const command = Command(fromHostString("/bin/cat"), RuntimeSlice.nil());
  assert.ok(Cmd.StdinPipe(command)[0]);
  assert.equal(Cmd.Start(command), undefined);
  assert.equal(Process.Kill(command.Process), undefined);
  assert.ok(Cmd.Wait(command) instanceof ExitError);
  assert.equal(ProcessState.ExitCode(command.ProcessState), -1n);
  assert.ok(Process.Kill(command.Process));
});

test("CommandContext cancellation belongs to the original context and survives Cmd assignment", () => {
  const name = fromHostString(process.execPath);
  const args = RuntimeSlice.literal([fromHostString("--version")]);
  assert.throws(() => CommandContext(undefined, name, args));
  const [parent, cancel] = WithCancel(Background());
  const source = CommandContext(parent, name, args);
  assert.ok(source?.Cancel !== undefined);
  const copy = OsExecCmdOperations.$copy(source);
  cancel();
  for (const command of [source, copy]) {
    const [output, failure] = Cmd.Output(command);
    assert.equal(output.length, 0);
    assert.equal(failure, parent.Err());
    assert.equal(command.Process, undefined);
    assert.equal(command.ProcessState, undefined);
  }
  const ready = CommandContext(Background(), name, args);
  assert.ok(ready);
  assert.equal(Cmd.Output(ready)[1], undefined);
  assert.equal(ProcessState.ExitCode(ready.ProcessState), 0n);
  assert.ok(Process.Kill(ready.Process));
  assert.ok(ready.Cancel?.());
  assert.equal(ProcessState.ExitCode(undefined), -1n);
});

test("CommandContext applies an actual deadline during synchronous child execution", () => {
  const [parent, cancel] = WithTimeout(Background(), new Duration(100_000_000n));
  try {
    const command = CommandContext(parent, fromHostString(process.execPath),
      RuntimeSlice.literal([fromHostString("-e"), fromHostString("setTimeout(() => {}, 5000)")]));
    assert.ok(command);
    const [, failure] = Cmd.Output(command);
    assert.ok(failure);
    assert.equal(ProcessState.ExitCode(command.ProcessState), -1n);
    assert.ok(command.ProcessState);
  } finally {
    cancel();
  }
});

test("Cmd.Output refuses unsupported Linux restrictions before starting a child", () => {
  for (const field of ["NoNewPrivs", "UseLandlock"] as const) {
    const command = Command(fromHostString(process.execPath), RuntimeSlice.literal([GoString.fromText("--version")]));
    assert.ok(command);
    command.SysProcAttr = new SysProcAttr();
    command.SysProcAttr[field] = true;
    const [output, error] = Cmd.Output(command);
    assert.equal(error?.Error()?.text(), "exec: SysProcAttr is not supported by Node");
    assert.equal(output.length, 0);
    assert.equal(command.Process, undefined);
  }
});

test("Cmd.Output captures stdout and preserves exit errors", () => {
  const success = Command(
    fromHostString(process.execPath),
    RuntimeSlice.literal([
      GoString.fromText("-e"),
      GoString.fromText("process.stdout.write('provider-output')"),
    ]),
  );
  assert.ok(success !== undefined);
  success.SysProcAttr = new SysProcAttr();
  success.SysProcAttr.LandlockFD = 8n;
  success.SysProcAttr.LandlockFlags = 1;
  const [output, outputError] = Cmd.Output(success);
  assert.equal(outputError, undefined);
  assert.equal(Buffer.from(sliceValues(output)).toString("utf8"), "provider-output");
  assert.ok(success.Process !== undefined);
  assert.ok(success.ProcessState !== undefined);
  assert.ok(success.Stdout !== undefined);
  assert.equal((Cmd.Output(success)[1]?.Error())?.text(), "exec: Stdout already set");

  const failure = Command(
    fromHostString(process.execPath),
    RuntimeSlice.literal([GoString.fromText("-e"), GoString.fromText("process.exit(7)")]),
  );
  assert.ok(failure !== undefined);
  const [failedOutput, failureError] = Cmd.Output(failure);
  assert.ok(failure.ProcessState);
  const snapshot = ProcessState.$copy(failure.ProcessState);
  const assigned = new ProcessState();
  ProcessState.$assign(assigned, snapshot);
  assert.equal(ProcessState.ExitCode(assigned), 7n);
  assert.equal(ProcessState.ExitCode(snapshot), 7n);
  assert.equal(failedOutput.length, 0);
  assert.equal((failureError?.Error())?.text(), "exit status 7");
});

test("Cmd.Output supplies selected environment entries", () => {
  const command = Command(
    fromHostString(process.execPath),
    RuntimeSlice.literal([
      GoString.fromText("-e"),
      GoString.fromText("process.stdout.write(process.env.GOTOTS_CHILD ?? '')"),
    ]),
  );
  assert.ok(command !== undefined);
  command.Env = RuntimeSlice.literal([GoString.fromText("GOTOTS_CHILD=present")]);
  const [output, error] = Cmd.Output(command);
  assert.equal(error, undefined);
  assert.equal(Buffer.from(sliceValues(output)).toString("utf8"), "present");
});

test("Cmd value operations preserve shallow Go struct assignment", () => {
  const source = Command(GoString.fromText("node"), RuntimeSlice.literal([GoString.fromText("source")]));
  const target = Command(GoString.fromText("node"), RuntimeSlice.literal([GoString.fromText("target")]));
  assert.ok(source !== undefined);
  assert.ok(target !== undefined);
  source.Env = RuntimeSlice.literal([GoString.fromText("VALUE=source")]);
  source.Dir = GoString.fromText("/source");
  source.WaitDelay = new Duration(7n);

  OsExecCmdOperations.$assign(target, source);
  assert.equal(target.Path, source.Path);
  assert.equal(target.Args, source.Args);
  assert.equal(target.Env, source.Env);
  assert.equal(target.Dir, source.Dir);
  assert.equal(target.WaitDelay, source.WaitDelay);

  const copied = OsExecCmdOperations.$copy(source);
  assert.notEqual(copied, source);
  assert.equal(copied.Args, source.Args);
  assert.equal(copied.Env, source.Env);
  assert.equal(copied.Dir, source.Dir);
  assert.equal(copied.WaitDelay, source.WaitDelay);
});
