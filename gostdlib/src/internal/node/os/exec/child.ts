import { spawn, type ChildProcess, type SpawnOptions } from "node:child_process";
import { constants } from "node:os";
import { BlockingPort, currentHost, type Host, publish, type Reply } from "../../blocking-port.js";

export interface Launch {
  readonly path: string;
  readonly args: string[];
  readonly options: SpawnOptions;
  readonly input: "pipe" | Uint8Array | undefined;
  readonly output: "pipe" | "capture" | "ignore";
  readonly waitDelay: number;
}

type Operation =
  | { readonly kind: "start"; readonly launch: Launch }
  | { readonly kind: "write"; readonly bytes: Uint8Array }
  | { readonly kind: "read"; readonly count: number }
  | { readonly kind: "close-input" | "close-output" | "wait" }
  | { readonly kind: "signal"; readonly number: number };

type Stream = "stdout" | "stderr";

function serve(host: Host): Promise<never> {
  return new Promise(() => {
    let child: ChildProcess | undefined;
    let finished: number | undefined;
    let awaitingExit = false;
    let timer: NodeJS.Timeout | undefined;
    let inputError: Error | undefined;
    let outputError: Error | undefined;
    let pendingRead = 0;
    const send = (reply: Reply): void => publish(host, reply);

    function read(): void {
      const output = child?.stdout;
      if (pendingRead === 0 || !output) {
        return;
      }
      if (output.readableLength !== 0) {
        const chunk: unknown = output.read(Math.min(output.readableLength, pendingRead));
        if (!(chunk instanceof Uint8Array)) {
          throw new TypeError("child stdout did not provide bytes");
        }
        pendingRead = 0;
        send(Uint8Array.from(chunk));
      } else if (outputError || output.readableEnded || output.destroyed) {
        pendingRead = 0;
        send(outputError ?? null);
      } else {
        output.read(0);
      }
    }

    function capture(stream: Stream, chunk: Uint8Array): void {
      publish(host, { stream, chunk: Uint8Array.from(chunk) });
    }

    function start(launch: Launch): void {
      const current = spawn(launch.path, launch.args, launch.options);
      child = current;
      current.once("error", send);
      current.once("spawn", () => {
        send(current.pid ?? new Error("missing child pid"));
      });
      current.stdin?.on("error", (failure: Error) => { inputError = failure; });
      if (launch.input !== "pipe") {
        current.stdin?.end(launch.input);
      }
      current.stderr?.on("data", (chunk: Uint8Array) => capture("stderr", chunk));
      if (launch.output === "pipe") {
        current.stdout?.on("readable", read);
        current.stdout?.once("end", read);
        current.stdout?.once("close", read);
        current.stdout?.once("error", (failure: Error) => {
          outputError = failure;
          read();
        });
      } else if (launch.output === "capture") {
        current.stdout?.on("data", (chunk: Uint8Array) => capture("stdout", chunk));
      }
      current.once("exit", () => {
        if (launch.waitDelay > 0) {
          timer = setTimeout(() => {
            publish(host, "delay");
            current.stdin?.destroy();
            current.stdout?.destroy();
            current.stderr?.destroy();
          }, launch.waitDelay);
        }
      });
      current.once("close", (status, signal) => {
        clearTimeout(timer);
        finished = status ?? (signal === null ? -1 : -constants.signals[signal]);
        if (awaitingExit) {
          send(finished);
        }
      });
    }

    host.port.on("message", (operation: Operation) => {
      try {
        if (operation.kind === "start") {
          start(operation.launch);
          return;
        }
        if (!child) {
          throw new Error("exec: not started");
        }
        switch (operation.kind) {
          case "write": {
            const input = child.stdin;
            if (inputError || !input || !input.writable) {
              send(inputError ?? new Error("broken pipe"));
            } else {
              input.write(operation.bytes, (failure) => send(failure ?? operation.bytes.length));
            }
            return;
          }
          case "read":
            pendingRead = operation.count;
            read();
            return;
          case "close-input":
            child.stdin?.end();
            send(0);
            return;
          case "close-output":
            child.stdout?.destroy();
            send(0);
            return;
          case "wait":
            if (finished === undefined) {
              awaitingExit = true;
            } else {
              send(finished);
            }
            return;
          case "signal":
            if (child.exitCode !== null || child.signalCode !== null) {
              send(new Error("os: process already finished"));
            } else {
              send(child.kill(operation.number) ? 0 : new Error("signal failed"));
            }
            return;
        }
      } catch (failure) {
        send(failure instanceof Error ? failure : new Error(String(failure)));
      }
    });
    host.port.once("close", () => {
      if (child && child.exitCode === null && child.signalCode === null) {
        child.kill("SIGKILL");
      }
      process.exit(0);
    });
    send(0);
  });
}

const host = currentHost("gotots:exec");
if (host) {
  await serve(host);
}

export class Child extends BlockingPort<Operation> {
  delayed = false;

  constructor(private readonly output: (stream: Stream, bytes: Uint8Array) => void) {
    super(import.meta.url, "gotots:exec");
  }

  protected override event(reply: unknown): void {
    if (reply === "delay") {
      this.delayed = true;
      return;
    }
    if (typeof reply !== "object" || reply === null || !("stream" in reply)
        || (reply.stream !== "stdout" && reply.stream !== "stderr")
        || !("chunk" in reply) || !(reply.chunk instanceof Uint8Array)) {
      throw new Error("invalid child I/O reply");
    }
    this.output(reply.stream, reply.chunk);
  }
}
