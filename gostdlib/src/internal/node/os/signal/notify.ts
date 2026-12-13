import { readFileSync } from "node:fs";
import type { GoSendChannel } from "@gotots/runtime/channel.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";

import { WithCancel, type CancelFunc, type Context } from "../../../../context.js";
import type { Signal as OsSignal } from "../../../../os.js";
import { Signal } from "../../../../syscall.js";
import { nodeSignalName } from "../../syscall/signal.js";

export interface SignalValues<Value> {
  read(value: Value | undefined): Signal | undefined;
  box(signal: Signal): Value;
}

export const providerSignals: SignalValues<OsSignal> = {
  read: (value) => value instanceof Signal ? value : undefined,
  box: (signal) => signal,
};

type Delivery = (signal: Signal) => void;

interface Listener {
  readonly name: NodeJS.Signals;
  readonly deliver: () => void;
  readonly receivers: Map<object, Delivery>;
}

const listeners = new Map<number, Listener>();
const enabled = new Set<number>();

function forSignals<Value>(
  signals: RuntimeSlice<Value | undefined>,
  values: SignalValues<Value>,
  visit: (number: number, name: NodeJS.Signals) => void,
): void {
  const select = (number: number): void => {
    const name = nodeSignalName(number);
    if (name !== undefined && name !== "SIGKILL" && name !== "SIGSTOP") visit(number, name);
  };
  if (signals.length === 0) {
    for (let number = 1; number <= 31; number += 1) select(number);
    return;
  }
  for (let index = 0; index < signals.length; index += 1) {
    const signal = values.read(signals.get(index));
    if (signal !== undefined) select(Number(signal.value));
  }
}

function subscribe<Value>(
  key: object,
  signals: RuntimeSlice<Value | undefined>,
  values: SignalValues<Value>,
  receive: Delivery,
): void {
  forSignals(signals, values, (number, name) => {
    let listener = listeners.get(number);
    if (listener === undefined) {
      const receivers = new Map<object, Delivery>();
      const deliver = (): void => {
        const signal = new Signal(BigInt(number));
        for (const handler of receivers.values()) handler(signal);
      };
      process.on(name, deliver);
      listener = { name, deliver, receivers };
      listeners.set(number, listener);
      enabled.add(number);
    }
    listener.receivers.set(key, receive);
  });
}

function removeListener(number: number, listener: Listener): void {
  listener.receivers.clear();
  process.removeListener(listener.name, listener.deliver);
  listeners.delete(number);
}

export function stopNotification(key: object | undefined): void {
  if (key === undefined) return;
  for (const [number, listener] of listeners) {
    if (listener.receivers.delete(key) && listener.receivers.size === 0) {
      removeListener(number, listener);
    }
  }
}

export function resetSignals<Value>(
  signals: RuntimeSlice<Value | undefined>,
  values: SignalValues<Value>,
): void {
  forSignals(signals, values, (number) => {
    const listener = listeners.get(number);
    if (listener !== undefined) removeListener(number, listener);
  });
}

export function signalIgnored(signal: Signal | undefined): boolean {
  if (signal === undefined || signal.value < 1n || signal.value > 64n) return false;
  if (enabled.has(Number(signal.value))) return false;
  const mask = /^SigIgn:\s*([\da-f]+)$/im.exec(readFileSync("/proc/self/status", "utf8"))?.[1];
  if (mask === undefined) throw new Error("Linux signal dispositions unavailable");
  return (BigInt("0x" + mask) & (1n << (signal.value - 1n))) !== 0n;
}

export function notify<Value>(
  channel: GoSendChannel<Value | undefined> | undefined,
  signals: RuntimeSlice<Value | undefined>,
  values: SignalValues<Value>,
): void {
  if (channel === undefined) GoPanic.raiseRuntime("os/signal: Notify using nil channel");
  subscribe(channel, signals, values, (signal) => {
    const send = channel.$selectSend(values.box(signal));
    if (!send.ready()) return;
    const outcome = send.commit();
    if (typeof outcome !== "boolean") GoPanic.rethrow(outcome);
  });
}

export function notifyContext<Value>(
  parent: Context | undefined,
  signals: RuntimeSlice<Value | undefined>,
  values: SignalValues<Value>,
): [Context | undefined, NonNullable<CancelFunc>] {
  const [context, cancel] = WithCancel(parent);
  let stopped = false;
  let unsubscribe = (): void => undefined;
  const stop = (): void => {
    if (stopped) return;
    stopped = true;
    unsubscribe();
    stopNotification(stop);
    cancel();
  };
  subscribe(stop, signals, values, stop);
  const done = context.Done();
  if (done !== undefined) unsubscribe = done.$observeClose(stop);
  return [context, stop];
}
