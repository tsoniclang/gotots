import { GoString } from "@gotots/runtime/string-value.js";
import type { GoError } from "@gotots/runtime/interface-value.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { gostring, int, uint8 } from "../../scalars.js";
import type { Addr, Conn, Listener } from "../../../net.js";
import type { Time } from "../../../time.js";
import { state as io } from "../../../io.js";
import { ProviderInterfaceValue } from "../../portable/io/value.js";
import { toHostString } from "../../portable/utf8/codec.js";
import { deadlineExceeded } from "../../portable/errors/sentinel.js";
import { integerFromHost } from "../../host-integer.js";
import { providerError, ProviderError } from "../../runtime/error.js";
import { bytes, writeBytes } from "../../runtime/slice.js";
import { BlockingPort, currentHost, type Reply } from "../blocking-port.js";
import { type Operation, serve } from "./unix-worker.js";

const host = currentHost("gotots:unix");
if (host) {
  await serve(host);
}

export const closed = ProviderError.fromText("use of closed network connection");

class Address extends ProviderInterfaceValue implements Addr {
  static readonly comparable = true;

  constructor(private readonly path: gostring) {
    super(Address);
  }

  Network(): gostring {
    return GoString.fromText("unix");
  }

  String(): gostring {
    return this.path;
  }
}

function failure(reply: Reply): GoError | undefined {
  return reply instanceof Error ? providerError(reply) : reply === -1 ? deadlineExceeded : undefined;
}

function deadline(time: Time): bigint | undefined {
  return time.IsZero() ? undefined : time.UnixMilli();
}

class Connection extends ProviderInterfaceValue implements Conn {
  static readonly comparable = true;
  readonly #remote = new Address(GoString.fromText("@"));
  #closed = false;
  #readDeadline: bigint | undefined;
  #writeDeadline: bigint | undefined;

  constructor(private readonly owner: UnixListener, private readonly id: number) {
    super(Connection);
  }

  LocalAddr(): Addr {
    return this.owner.Addr();
  }

  RemoteAddr(): Addr {
    return this.#remote;
  }

  Read(buffer: RuntimeSlice<uint8>): [int, GoError | undefined] {
    if (this.#closed || buffer.length === 0) {
      return [0n, this.#closed ? closed : undefined];
    }
    const reply = this.owner.port.request({
      kind: "connection", id: this.id,
      request: { kind: "read", length: buffer.length, deadline: this.#readDeadline },
    });
    if (reply instanceof Uint8Array) {
      return [integerFromHost(writeBytes(buffer, reply)), undefined];
    }
    return [0n, reply === null ? io.EOF : failure(reply)];
  }

  Write(buffer: RuntimeSlice<uint8>): [int, GoError | undefined] {
    if (this.#closed) {
      return [0n, closed];
    }
    const reply = this.owner.port.request({
      kind: "connection", id: this.id,
      request: { kind: "write", bytes: bytes(buffer), deadline: this.#writeDeadline },
    });
    return typeof reply === "number" && reply >= 0 ? [integerFromHost(reply), undefined] : [0n, failure(reply)];
  }

  SetDeadline(time: Time): GoError | undefined {
    this.SetReadDeadline(time);
    return this.SetWriteDeadline(time);
  }

  SetReadDeadline(time: Time): GoError | undefined {
    this.#readDeadline = deadline(time);
    return this.#closed ? closed : undefined;
  }

  SetWriteDeadline(time: Time): GoError | undefined {
    this.#writeDeadline = deadline(time);
    return this.#closed ? closed : undefined;
  }

  Close(): GoError | undefined {
    if (this.#closed) {
      return closed;
    }
    this.#closed = true;
    const reply = this.owner.port.request({ kind: "connection", id: this.id, request: { kind: "close" } });
    this.owner.release();
    return failure(reply);
  }
}

class UnixListener extends ProviderInterfaceValue implements Listener {
  static readonly comparable = true;
  #closed = false;
  #owners = 1;

  constructor(readonly port: BlockingPort<Operation>, private readonly address: Addr) {
    super(UnixListener);
  }

  Accept(): [Conn | undefined, GoError | undefined] {
    if (this.#closed) {
      return [undefined, closed];
    }
    const reply = this.port.request({ kind: "accept" });
    if (typeof reply !== "number") {
      return [undefined, failure(reply)];
    }
    this.#owners++;
    return [new Connection(this, reply), undefined];
  }

  Addr(): Addr {
    return this.address;
  }

  Close(): GoError | undefined {
    if (this.#closed) {
      return closed;
    }
    this.#closed = true;
    const reply = this.port.request({ kind: "stop" });
    this.release();
    return failure(reply);
  }

  release(): void {
    if (--this.#owners === 0) {
      this.port.close();
    }
  }
}

export function listenUnix(address: gostring): [Listener | undefined, GoError | undefined] {
  const path = toHostString(address);
  if (!path || path.includes("\0") || Buffer.byteLength(path) > (path.startsWith("@") ? 108 : 107)) {
    return [undefined, ProviderError.fromText("listen unix " + address.text() + ": bind: invalid argument")];
  }
  const port = new BlockingPort<Operation>(import.meta.url, "gotots:unix");
  const reply = port.request({ kind: "listen", path: path.startsWith("@") ? "\0" + path.slice(1) : path });
  if (reply instanceof Error) {
    port.close();
    return [undefined, providerError(reply)];
  }
  return [new UnixListener(port, new Address(address)), undefined];
}
