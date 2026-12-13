import type {
  GoError,
  GoInterfaceValue,
} from "@gotots/runtime/interface-value.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { gostring, int, uint8 } from "@gotots/gostdlib/internal/scalars.js";

import type { Time } from "./time.js";
import { closed, listenUnix } from "./internal/node/net/unix.js";
import { ProviderError } from "./internal/runtime/error.js";

export const state: { ErrClosed: GoError } = {
  ErrClosed: closed,
};

export interface Addr extends GoInterfaceValue {
  Network(): gostring;
  String(): gostring;
}

export interface Conn extends GoInterfaceValue {
  Close(): GoError | undefined;
  LocalAddr(): Addr | undefined;
  Read(b: RuntimeSlice<uint8>): [int, GoError | undefined];
  RemoteAddr(): Addr | undefined;
  SetDeadline(t: Time): GoError | undefined;
  SetReadDeadline(t: Time): GoError | undefined;
  SetWriteDeadline(t: Time): GoError | undefined;
  Write(b: RuntimeSlice<uint8>): [int, GoError | undefined];
}

export interface Listener extends GoInterfaceValue {
  Accept(): [Conn | undefined, GoError | undefined];
  Addr(): Addr | undefined;
  Close(): GoError | undefined;
}

export function Listen(
  network: gostring,
  address: gostring,
): [Listener | undefined, GoError | undefined] {
  if (network.text() === "unix") {
    return listenUnix(address);
  }
  return [
    undefined,
    ProviderError.fromText(`net.Listen ${network.text()} is not implemented by this backend`),
  ];
}
