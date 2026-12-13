import type { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { bool } from "@gotots/gostdlib/internal/scalars.js";

import { goInterfaceEqual } from "../../runtime/interface.js";

interface Entry {
  readonly key: GoInterfaceValue | undefined;
  value: GoInterfaceValue | undefined;
}

export class Map {
  readonly #entries: Entry[] = [];
  #used = false;

  static $copy(source: Map): Map {
    const target = new Map();
    Map.$assign(target, source);
    return target;
  }

  static $assign(target: Map, source: Map): void {
    if (target === source) return;
    if (source.#used) {
      GoPanic.raiseRuntime("sync.Map must not be copied after first use");
    }
    target.#entries.splice(0);
    target.#used = false;
  }

  static Clear(receiver: Map | undefined): void {
    Map.#require(receiver).#entries.splice(0);
  }

  static Delete(receiver: Map | undefined, key: GoInterfaceValue | undefined): void {
    Map.LoadAndDelete(receiver, key);
  }

  static LoadAndDelete(
    receiver: Map | undefined,
    key: GoInterfaceValue | undefined,
  ): [GoInterfaceValue | undefined, bool] {
    const entries = Map.#require(receiver).#entries;
    const index = entries.findIndex((entry) => goInterfaceEqual(entry.key, key));
    if (index < 0) return [undefined, false];
    const [removed] = entries.splice(index, 1);
    if (removed === undefined) throw new Error("sync.Map lost a matched entry");
    return [removed.value, true];
  }

  static Load(
    receiver: Map | undefined,
    key: GoInterfaceValue | undefined,
  ): [GoInterfaceValue | undefined, bool] {
    const entry = Map.#require(receiver).#entries.find(
      (candidate) => goInterfaceEqual(candidate.key, key),
    );
    return entry === undefined ? [undefined, false] : [entry.value, true];
  }

  static LoadOrStore(
    receiver: Map | undefined,
    key: GoInterfaceValue | undefined,
    value: GoInterfaceValue | undefined,
  ): [GoInterfaceValue | undefined, bool] {
    const map = Map.#require(receiver);
    const entry = map.#entries.find(
      (candidate) => goInterfaceEqual(candidate.key, key),
    );
    if (entry !== undefined) {
      return [entry.value, true];
    }
    map.#entries.push({ key, value });
    return [value, false];
  }

  static Range(
    receiver: Map | undefined,
    f: ((
      key: GoInterfaceValue | undefined,
      value: GoInterfaceValue | undefined,
    ) => bool) | undefined,
  ): void {
    if (f === undefined) {
      GoPanic.raiseRuntime("sync.Map.Range called with nil function");
    }
    for (const entry of [...Map.#require(receiver).#entries]) {
      if (!f(entry.key, entry.value)) {
        return;
      }
    }
  }

  static Store(
    receiver: Map | undefined,
    key: GoInterfaceValue | undefined,
    value: GoInterfaceValue | undefined,
  ): void {
    const map = Map.#require(receiver);
    const entry = map.#entries.find(
      (candidate) => goInterfaceEqual(candidate.key, key),
    );
    if (entry === undefined) {
      map.#entries.push({ key, value });
    } else {
      entry.value = value;
    }
  }

  static #require(receiver: Map | undefined): Map {
    if (receiver === undefined) {
      GoPanic.raiseRuntime("sync.Map method called with nil receiver");
    }
    receiver.#used = true;
    return receiver;
  }
}
