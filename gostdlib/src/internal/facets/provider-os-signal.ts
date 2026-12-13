import type { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import type { GoRecovery } from "@gotots/runtime/panic.js";
import type { GoSendChannel } from "@gotots/runtime/channel.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { bool, gostring } from "@gotots/gostdlib/internal/scalars.js";

import type { CancelFunc, Context as ProviderContext } from "../../context.js";
import type { Process } from "../../os.js";
import type { Signal } from "../../syscall.js";
import type { RuntimeValueAdapter } from "../portable/reflect/runtime-value-members.js";
import { signalProcess } from "../node/os/process.js";
import { notify, notifyContext, resetSignals, signalIgnored, type SignalValues } from "../node/os/signal/notify.js";
import type { CanonicalError } from "./provider-io-contract.js";
import type { ProviderErrorInterface } from "./provider-error.js";

export type { CanonicalError } from "./provider-io-contract.js";
export type { Context as ProviderContext } from "../../context.js";
export type { ProviderErrorInterface } from "./provider-error.js";

export interface CanonicalSignal extends GoInterfaceValue {
  Signal(recovery?: GoRecovery): void;
  String(recovery?: GoRecovery): gostring;
}

type SignalAdapter = RuntimeValueAdapter<Signal, CanonicalSignal>;

function signalsOf(adapter: SignalAdapter): SignalValues<CanonicalSignal> {
  return {
    read: (value) => adapter.$is(value) ? value.$go$value : undefined,
    box: (signal) => new adapter(signal),
  };
}

export function OsSignalNotify(
  channel: GoSendChannel<CanonicalSignal | undefined> | undefined,
  signals: RuntimeSlice<CanonicalSignal | undefined>,
  adapter: SignalAdapter,
): void {
  notify(channel, signals, signalsOf(adapter));
}

export function OsSignalReset(
  signals: RuntimeSlice<CanonicalSignal | undefined>,
  adapter: SignalAdapter,
): void {
  resetSignals(signals, signalsOf(adapter));
}

export function OsSignalIgnored(
  signal: CanonicalSignal | undefined,
  adapter: SignalAdapter,
): bool {
  return signalIgnored(signalsOf(adapter).read(signal));
}

export function OsSignalNotifyContextDirect(
  parent: ProviderContext | undefined,
  signals: RuntimeSlice<CanonicalSignal | undefined>,
  adapter: SignalAdapter,
): [ProviderContext | undefined, NonNullable<CancelFunc>] {
  return notifyContext(parent, signals, signalsOf(adapter));
}

export function OsProcessSignalCanonical(
  receiver: Process | undefined,
  signal: CanonicalSignal | undefined,
  adapter: SignalAdapter,
): CanonicalError | undefined {
  return signalProcess(receiver, signalsOf(adapter).read(signal));
}
