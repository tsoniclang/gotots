import {
  isMainThread,
  MessageChannel,
  MessagePort,
  receiveMessageOnPort,
  Worker,
  workerData,
} from "node:worker_threads";

export interface Host {
  readonly port: MessagePort;
  readonly wake: Int32Array;
}

export type Reply = number | Uint8Array | null | Error;

type Role = "gotots:exec" | "gotots:unix";

function selected(data: unknown, role: Role): data is Host {
  return !isMainThread && typeof data === "object" && data !== null
    && "role" in data && data.role === role
    && "port" in data && data.port instanceof MessagePort
    && "wake" in data && data.wake instanceof Int32Array
    && data.wake.buffer instanceof SharedArrayBuffer;
}

export function currentHost(role: Role): Host | undefined {
  const data: unknown = workerData;
  if (!selected(data, role)) {
    return undefined;
  }
  process.once("exit", () => {
    Atomics.store(data.wake, 1, 1);
    Atomics.add(data.wake, 0, 1);
    Atomics.notify(data.wake, 0);
  });
  return data;
}

export function publish(host: Host, message: Reply | object | string): void {
  host.port.postMessage(message);
  Atomics.add(host.wake, 0, 1);
  Atomics.notify(host.wake, 0);
}

export class BlockingPort<Request> {
  readonly #port: MessagePort;
  readonly #wake = new Int32Array(new SharedArrayBuffer(8));
  #closed = false;

  constructor(moduleURL: string, role: Role) {
    const { port1, port2 } = new MessageChannel();
    this.#port = port1;
    const worker = new Worker(new URL(moduleURL), {
      execArgv: [],
      workerData: { role, port: port2, wake: this.#wake },
      transferList: [port2],
    });
    worker.unref();
    port1.unref();
    const ready = this.receive(true);
    if (ready !== 0) {
      this.close();
      throw ready instanceof Error ? ready : new Error("invalid host I/O worker startup");
    }
  }

  request(operation: Request): Reply {
    if (this.#closed) {
      return new Error("file already closed");
    }
    this.#port.postMessage(operation);
    return this.receive(false);
  }

  protected event(_message: unknown): void {
    throw new TypeError("unexpected host I/O notification");
  }

  private receive(starting: boolean): Reply {
    for (;;) {
      const sequence = Atomics.load(this.#wake, 0);
      const envelope = receiveMessageOnPort(this.#port);
      if (envelope === undefined) {
        if (Atomics.load(this.#wake, 1) !== 0 ||
            Atomics.wait(this.#wake, 0, sequence, starting ? 30000 : undefined) === "timed-out") {
          return new Error("host I/O worker unavailable");
        }
        continue;
      }
      const reply: unknown = envelope.message;
      if (reply === null || typeof reply === "number" || reply instanceof Error || reply instanceof Uint8Array) {
        return reply;
      }
      this.event(reply);
    }
  }

  close(): void {
    this.#closed = true;
    this.#port.close();
  }
}
