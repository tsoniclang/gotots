import type { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { bool } from "@gotots/gostdlib/internal/scalars.js";

import { goInterfaceEqual } from "../../runtime/interface.js";

interface Entry {
  readonly key: GoInterfaceValue | undefined;
  value: GoInterfaceValue | undefined;
  next: Entry | undefined;
}

export class Map {
  readonly #buckets = new globalThis.Map<number, Entry>();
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
    target.#buckets.clear();
    target.#used = false;
  }

  static Clear(receiver: Map | undefined): void {
    Map.#require(receiver).#buckets.clear();
  }

  static Delete(receiver: Map | undefined, key: GoInterfaceValue | undefined): void {
    Map.#require(receiver).#access("delete", key, undefined);
  }

  static LoadAndDelete(
    receiver: Map | undefined,
    key: GoInterfaceValue | undefined,
  ): [GoInterfaceValue | undefined, bool] {
    const entry = Map.#require(receiver).#access("delete", key, undefined);
    return entry === undefined ? [undefined, false] : [entry.value, true];
  }

  static Load(
    receiver: Map | undefined,
    key: GoInterfaceValue | undefined,
  ): [GoInterfaceValue | undefined, bool] {
    const entry = Map.#require(receiver).#access("load", key, undefined);
    return entry === undefined ? [undefined, false] : [entry.value, true];
  }

  static LoadOrStore(
    receiver: Map | undefined,
    key: GoInterfaceValue | undefined,
    value: GoInterfaceValue | undefined,
  ): [GoInterfaceValue | undefined, bool] {
    const entry = Map.#require(receiver).#access("loadOrStore", key, value);
    return entry === undefined ? [value, false] : [entry.value, true];
  }

  static Range(
    receiver: Map | undefined,
    f: ((
      key: GoInterfaceValue | undefined,
      value: GoInterfaceValue | undefined,
    ) => bool) | undefined,
  ): void {
    const snapshot: Entry[] = [];
    for (const head of Map.#require(receiver).#buckets.values()) {
      for (let entry: Entry | undefined = head; entry !== undefined; entry = entry.next) {
        snapshot.push(entry);
      }
    }
    for (const entry of snapshot) {
      if (f === undefined) {
        GoPanic.raiseRuntime("sync.Map.Range called with nil function");
      }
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
    Map.#require(receiver).#access("store", key, value);
  }

  #access(
    operation: "load" | "delete" | "store" | "loadOrStore",
    key: GoInterfaceValue | undefined,
    value: GoInterfaceValue | undefined,
  ): Entry | undefined {
    const hash = key === undefined ? 0 : key.$go$hash();
    let previous: Entry | undefined;
    let entry = this.#buckets.get(hash);
    while (entry !== undefined && !goInterfaceEqual(entry.key, key)) {
      previous = entry;
      entry = entry.next;
    }
    if (entry === undefined) {
      if (operation === "store" || operation === "loadOrStore") {
        const added = { key, value, next: undefined };
        if (previous === undefined) this.#buckets.set(hash, added);
        else previous.next = added;
      }
    } else if (operation === "store") {
      entry.value = value;
    } else if (operation === "delete") {
      if (previous !== undefined) previous.next = entry.next;
      else if (entry.next !== undefined) this.#buckets.set(hash, entry.next);
      else this.#buckets.delete(hash);
    }
    return entry;
  }

  static #require(receiver: Map | undefined): Map {
    if (receiver === undefined) {
      GoPanic.raiseRuntime("sync.Map method called with nil receiver");
    }
    receiver.#used = true;
    return receiver;
  }
}
