import { GoMapHash } from "@gotots/runtime/map.js";
import { GoPanic } from "@gotots/runtime/panic.js";

export class Once {
  #state: "idle" | "running" | "done" = "idle";

  static $copy(source: Once): Once {
    const result = new Once();
    Once.$assign(result, source);
    return result;
  }

  static $assign(target: Once, source: Once): void {
    target.#state = source.#state;
  }

  static $equal(left: Once, right: Once): boolean {
    return left.#state === right.#state;
  }

  static $hash(source: Once): number {
    return GoMapHash.string(source.#state);
  }

  static Do(
    receiver: Once | undefined,
    f: (() => void) | undefined,
  ): void {
    if (receiver === undefined) {
      throw new TypeError("Once.Do called with nil receiver");
    }
    if (receiver.#state === "done") {
      return;
    }
    if (receiver.#state === "running") {
      GoPanic.raiseRuntime(
        "sync: Once.Do would block under serial execution",
      );
    }
    receiver.#state = "running";
    try {
      if (f === undefined) {
        GoPanic.raiseRuntime("sync.Once.Do called with nil function");
      }
      f();
    } finally {
      receiver.#state = "done";
    }
  }
}

export function OnceFunc(callback: (() => void) | undefined): () => void {
  return onceResult("OnceFunc", callback);
}

export function OnceValue<Value>(callback: (() => Value) | undefined): () => Value {
  return onceResult("OnceValue", callback);
}

export function OnceValues<First, Second>(
  callback: (() => [First, Second]) | undefined,
): () => [First, Second] {
  const pair = onceResult("OnceValues", callback);
  return () => {
    const result = pair();
    return [result[0], result[1]];
  };
}

function onceResult<Value>(operation: string, callback: (() => Value) | undefined): () => Value {
  type Outcome =
    | { readonly kind: "idle" }
    | { readonly kind: "running" }
    | { readonly kind: "done"; readonly value: Value }
    | { readonly kind: "panicked"; readonly value: unknown };
  let outcome: Outcome = { kind: "idle" };
  return (): Value => {
    if (outcome.kind === "panicked") {
      throw outcome.value;
    }
    if (outcome.kind === "done") {
      return outcome.value;
    }
    if (outcome.kind === "running") {
      GoPanic.raiseRuntime(
        `sync: ${operation} would block under serial execution`,
      );
    }
    outcome = { kind: "running" };
    try {
      if (callback === undefined) {
        GoPanic.raiseRuntime(`sync.${operation} called with nil function`);
      }
      const value = callback();
      outcome = { kind: "done", value };
      return value;
    } catch (failure) {
      outcome = { kind: "panicked", value: failure };
      throw failure;
    } finally {
      callback = undefined;
    }
  };
}
