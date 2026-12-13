import type { GoError } from "@gotots/runtime/interface-value.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { int, uint8 } from "../../../scalars.js";
import { state as io, type ReadCloser, type WriteCloser } from "../../../../io.js";
import { ProviderInterfaceValue } from "../../../portable/io/value.js";
import { ProviderError } from "../../../runtime/error.js";
import { bytes, writeBytes } from "../../../runtime/slice.js";
import type { Child } from "./child.js";
import type { CommandValue } from "./command.js";

const pipeType = Object.freeze({ comparable: true });
const closed = ProviderError.fromText("file already closed");

abstract class End extends ProviderInterfaceValue {
  child: Child | undefined;
  closed = false;

  constructor() {
    super(pipeType);
  }
}

export class Input extends End implements ReadCloser {
  Read(): [int, GoError | undefined] {
    return [0n, closed];
  }

  Close(): GoError | undefined {
    this.closed = true;
    return undefined;
  }
}

export class Output extends End implements WriteCloser {
  Write(): [int, GoError | undefined] {
    return [0n, closed];
  }

  Close(): GoError | undefined {
    this.closed = true;
    return undefined;
  }
}

class Writer extends End implements WriteCloser {
  constructor(private readonly input: Input) {
    super();
  }

  Write(source: RuntimeSlice<uint8>): [int, GoError | undefined] {
    if (this.closed || !this.input.child) {
      return [0n, closed];
    }
    const written = this.input.child.request({ kind: "write", bytes: bytes(source) });
    if (written instanceof Error) {
      return [0n, ProviderError.fromText(written.message)];
    }
    if (typeof written !== "number") {
      throw new Error("invalid child write count");
    }
    return [BigInt(written), undefined];
  }

  Close(): GoError | undefined {
    if (this.closed) {
      return closed;
    }
    this.closed = true;
    const result = this.input.child?.request({ kind: "close-input" });
    return result instanceof Error ? ProviderError.fromText(result.message) : undefined;
  }
}

class Reader extends End implements ReadCloser {
  constructor(private readonly output: Output) {
    super();
  }

  Read(target: RuntimeSlice<uint8>): [int, GoError | undefined] {
    if (this.closed || !this.output.child) {
      return [0n, closed];
    }
    if (target.length === 0) {
      return [0n, undefined];
    }
    const chunk = this.output.child.request({ kind: "read", count: target.length });
    if (chunk === null) {
      return [0n, io.EOF];
    }
    if (chunk instanceof Error) {
      return [0n, ProviderError.fromText(chunk.message)];
    }
    if (!(chunk instanceof Uint8Array)) {
      throw new Error("invalid child read");
    }
    return [BigInt(writeBytes(target, chunk)), undefined];
  }

  Close(): GoError | undefined {
    if (this.closed) {
      return closed;
    }
    this.closed = true;
    const result = this.output.child?.request({ kind: "close-output" });
    return result instanceof Error ? ProviderError.fromText(result.message) : undefined;
  }
}

export function stdinPipe(command: CommandValue): [WriteCloser | undefined, GoError | undefined] {
  if (command.Stdin !== undefined) {
    return [undefined, ProviderError.fromText("exec: Stdin already set")];
  }
  if (command.Process !== undefined) {
    return [undefined, ProviderError.fromText("exec: StdinPipe after process started")];
  }
  const input = new Input();
  command.Stdin = input;
  return [new Writer(input), undefined];
}

export function stdoutPipe(command: CommandValue): [ReadCloser | undefined, GoError | undefined] {
  if (command.Stdout !== undefined) {
    return [undefined, ProviderError.fromText("exec: Stdout already set")];
  }
  if (command.Process !== undefined) {
    return [undefined, ProviderError.fromText("exec: StdoutPipe after process started")];
  }
  const output = new Output();
  command.Stdout = output;
  return [new Reader(output), undefined];
}
