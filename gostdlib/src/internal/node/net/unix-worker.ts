import { createServer, type Socket } from "node:net";
import { type Host, type Reply, publish } from "../blocking-port.js";

type StreamRequest =
  | { readonly kind: "read"; readonly length: number; readonly deadline?: bigint | undefined }
  | { readonly kind: "write"; readonly bytes: Uint8Array; readonly deadline?: bigint | undefined }
  | { readonly kind: "close" };

export type Operation =
  | { readonly kind: "listen"; readonly path: string }
  | { readonly kind: "accept" | "stop" }
  | { readonly kind: "connection"; readonly id: number; readonly request: StreamRequest };

interface Stream {
  readonly socket: Socket;
  failure?: Error;
}

function transfer(stream: Stream, request: Exclude<StreamRequest, { kind: "close" }>, send: (result: Reply) => void): void {
  const { socket } = stream;
  let timer: NodeJS.Timeout | undefined;
  let done = false;

  function finish(result: Reply): void {
    if (done) {
      return;
    }
    done = true;
    clearTimeout(timer);
    socket.off("readable", read);
    socket.off("end", read);
    socket.off("close", read);
    socket.off("error", finish);
    send(result);
  }

  function read(): void {
    if (request.kind !== "read" || done) {
      return;
    }
    if (socket.readableLength !== 0) {
      const bytes: unknown = socket.read(Math.min(socket.readableLength, request.length));
      if (!(bytes instanceof Uint8Array)) {
        throw new TypeError("Unix stream did not provide bytes");
      }
      finish(Uint8Array.from(bytes));
    } else if (stream.failure || socket.readableEnded || socket.destroyed) {
      finish(stream.failure ?? null);
    } else {
      socket.read(0);
    }
  }

  function arm(): void {
    if (request.deadline === undefined) {
      return;
    }
    const delay = request.deadline - BigInt(Date.now());
    if (delay <= 0n) {
      finish(-1);
    } else {
      timer = setTimeout(arm, Number(delay > 2147483647n ? 2147483647n : delay));
    }
  }

  arm();
  if (done) {
    return;
  }
  socket.once("error", finish);
  if (request.kind === "write") {
    if (stream.failure || !socket.writable) {
      finish(stream.failure ?? new Error("broken pipe"));
    } else {
      socket.write(request.bytes, (failure) => finish(failure ?? request.bytes.length));
    }
  } else {
    socket.on("readable", read);
    socket.once("end", read);
    socket.once("close", read);
    read();
  }
}

export function serve(host: Host): Promise<never> {
  return new Promise(() => {
    const send = (result: Reply): void => publish(host, result);
    const streams = new Map<number, Stream>();
    const pending: number[] = [];
    let accepting = false;
    let next = 0;
    const server = createServer({ allowHalfOpen: true, pauseOnConnect: true }, (socket) => {
      const stream: Stream = { socket };
      socket.on("error", (failure) => { stream.failure = failure; });
      const id = ++next;
      streams.set(id, stream);
      if (accepting) {
        accepting = false;
        send(id);
      } else {
        pending.push(id);
      }
    });
    server.on("error", (failure) => {
      if (accepting || !server.listening) {
        accepting = false;
        send(failure);
      }
    });
    host.port.on("message", (operation: Operation) => {
      try {
        switch (operation.kind) {
          case "listen":
            server.listen(operation.path, () => send(0));
            return;
          case "stop":
            server.close();
            for (const id of pending) {
              streams.get(id)?.socket.destroy();
              streams.delete(id);
            }
            pending.length = 0;
            send(0);
            return;
          case "accept": {
            const available = pending.shift();
            if (available === undefined) {
              accepting = true;
            } else {
              send(available);
            }
            return;
          }
          case "connection": {
            const stream = streams.get(operation.id);
            if (!stream) {
              send(new Error("closed socket"));
            } else if (operation.request.kind === "close") {
              streams.delete(operation.id);
              stream.socket.destroy();
              send(0);
            } else {
              transfer(stream, operation.request, send);
            }
            return;
          }
        }
      } catch (failure) {
        send(failure instanceof Error ? failure : new Error(String(failure)));
      }
    });
    host.port.once("close", () => {
      if (server.listening) {
        server.close();
      }
      for (const stream of streams.values()) {
        stream.socket.destroy();
      }
      process.exit(0);
    });
    send(0);
  });
}
