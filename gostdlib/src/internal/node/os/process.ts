import type { GoError } from "@gotots/runtime/interface-value.js";
import type { int64 } from "@gotots/gostdlib/internal/scalars.js";
import {
  hostInteger,
  integerFromHost,
} from "../../host-integer.js";
import { nodeError } from "./error.js";
import { Kill, type Signal } from "../../../syscall.js";
import { ProviderError } from "../../runtime/error.js";

const processDone = ProviderError.fromText("os: process already finished");

export interface ProcessValue {
  readonly Pid: int64;
}

type SignalHandler = (number: number) => GoError | undefined;
const handlers = new WeakMap<ProcessValue, SignalHandler>();

export function bindSignalHandler(process: ProcessValue, handler: SignalHandler): void {
  handlers.set(process, handler);
}

export function markFinished(process: ProcessValue): void {
  handlers.set(process, () => processDone);
}

export function assignProcess(target: ProcessValue, source: ProcessValue): void {
  const handler = handlers.get(source);
  if (handler !== undefined) {
    handlers.set(target, handler);
  } else {
    handlers.delete(target);
  }
}

export function signalProcess(
  receiver: ProcessValue | undefined,
  signal: Signal | undefined,
): GoError | undefined {
  if (receiver === undefined || signal === undefined) {
    return nodeError("invalid", "signal");
  }
  const handler = handlers.get(receiver);
  if (handler !== undefined) {
    return handler(hostInteger(signal.value));
  }
  return Kill(receiver.Pid, signal);
}

export function getProcessID(): int64 {
  return integerFromHost(process.pid);
}

export function exitProcess(code: int64): never {
  process.exit(hostInteger(code));
}
