import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { GoError } from "@gotots/runtime/interface-value.js";
import type { uint8 } from "../scalars.js";
import { Cmd, ExitError } from "../../os/exec.js";
import { assignCommandState } from "../node/os/exec/command.js";

export { CommandContext, ExitError as OsExecExitErrorOperations } from "../../os/exec.js";
export type { Context as ProviderContext } from "../../context.js";
export type { ProviderErrorInterface } from "./provider-error.js";
export type { Reader as ProviderReader, Writer as ProviderWriter } from "../../io.js";

type BoxExit = (failure: ExitError) => GoError;

function commandFailure(failure: GoError | undefined, box: BoxExit): GoError | undefined {
  return failure instanceof ExitError ? box(failure) : failure;
}

export function CmdWait(receiver: Cmd | undefined, box: BoxExit): GoError | undefined {
  return commandFailure(Cmd.Wait(receiver), box);
}

export function CmdOutput(receiver: Cmd | undefined, box: BoxExit): [RuntimeSlice<uint8>, GoError | undefined] {
  const [bytes, failure] = Cmd.Output(receiver);
  return [bytes, commandFailure(failure, box)];
}

export class OsExecCmdOperations {
  static $copy(source: Cmd): Cmd {
    const target = new Cmd();
    OsExecCmdOperations.$assign(target, source);
    return target;
  }

  static $assign(target: Cmd, source: Cmd): void {
    if (target === source) {
      return;
    }
    target.Path = source.Path;
    target.Args = source.Args;
    target.Env = source.Env;
    target.Dir = source.Dir;
    target.Stdin = source.Stdin;
    target.Stdout = source.Stdout;
    target.Stderr = source.Stderr;
    target.ExtraFiles = source.ExtraFiles;
    target.SysProcAttr = source.SysProcAttr;
    target.Process = source.Process;
    target.ProcessState = source.ProcessState;
    target.Err = source.Err;
    target.Cancel = source.Cancel;
    target.WaitDelay = source.WaitDelay;
    assignCommandState(target, source);
  }
}
