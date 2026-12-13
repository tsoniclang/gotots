import type { GoSendChannel } from "@gotots/runtime/channel.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { bool } from "@gotots/gostdlib/internal/scalars.js";
import type { CancelFunc, Context } from "../context.js";
import type { Signal } from "../os.js";
import {
  notify, notifyContext, providerSignals, resetSignals, signalIgnored, stopNotification,
} from "../internal/node/os/signal/notify.js";

export function Notify(
  channel: GoSendChannel<Signal | undefined> | undefined,
  signals: RuntimeSlice<Signal | undefined>,
): void {
  notify(channel, signals, providerSignals);
}

export function Stop(channel: GoSendChannel<Signal | undefined> | undefined): void {
  stopNotification(channel);
}

export function Reset(signals: RuntimeSlice<Signal | undefined>): void {
  resetSignals(signals, providerSignals);
}

export function Ignored(signal: Signal | undefined): bool {
  return signalIgnored(providerSignals.read(signal));
}

export function NotifyContext(
  parent: Context | undefined,
  signals: RuntimeSlice<Signal | undefined>,
): [Context | undefined, NonNullable<CancelFunc>] {
  return notifyContext(parent, signals, providerSignals);
}
