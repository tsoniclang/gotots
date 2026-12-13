import assert from "node:assert/strict";
import test from "node:test";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import { Background } from "../src/context.js";
import { GoString } from "@gotots/runtime/string-value.js";
import { ProviderError } from "../src/internal/runtime/error.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { GoSendChannel } from "@gotots/runtime/channel.js";
import { Ignored, Notify, NotifyContext, Reset, Stop } from "../src/os/signal.js";
import type { Signal as OsSignal } from "../src/os.js";
import { SIGINT, SIGTERM, Signal } from "../src/syscall.js";

test("NotifyContext owns and releases its Node signal listener", () => {
  const listenersBefore = process.listenerCount("SIGINT");
  const [context, stop] = NotifyContext(
    Background(),
    RuntimeSlice.literal<OsSignal | undefined>([SIGINT]),
  );
  assert.ok(context !== undefined);
  assert.equal(process.listenerCount("SIGINT"), listenersBefore + 1);
  stop();
  assert.equal(process.listenerCount("SIGINT"), listenersBefore);
  assert.notEqual(context.Err(), undefined);
});

class Sink implements GoSendChannel<OsSignal | undefined> {
  attempts = 0;
  readonly values: (OsSignal | undefined)[] = [];
  $length(): number { return this.values.length; }
  $capacity(): number { return 1; }
  send(): never { throw new Error("must not issue a blocking send"); }
  close(): never { throw new Error("notification cannot close the caller's channel"); }
  $selectSend(value: OsSignal | undefined) {
    this.attempts += 1;
    return {
      ready: () => this.$length() < this.$capacity(),
      commit: () => {
        assert.ok(this.$length() < this.$capacity());
        this.values.push(value);
        return true;
      },
    };
  }
}

test("channel signals share a listener, are nonblocking and reset per signal", () => {
  const interrupt = RuntimeSlice.literal<OsSignal | undefined>([SIGINT]);
  const pair = RuntimeSlice.literal<OsSignal | undefined>([SIGINT, SIGTERM, SIGINT]);
  const first = new Sink();
  const second = new Sink();
  const before = process.listenerCount("SIGINT");
  const [context, stop] = NotifyContext(Background(), interrupt);
  try {
    assert.throws(() => Notify(undefined, interrupt), GoPanic);
    Notify(first, interrupt);
    Notify(first, pair);
    Notify(second, pair);
    assert.equal(process.listenerCount("SIGINT"), before + 1);
    assert.equal(Ignored(SIGINT), false);
    process.emit("SIGINT", "SIGINT");
    assert.notEqual(context?.Err(), undefined);
    process.emit("SIGINT", "SIGINT");
    assert.equal(first.attempts, 2);
    assert.equal(second.attempts, 2);
    assert.equal(first.values.length, 1);
    assert.equal(first.values[0]?.$go$equal(SIGINT), true);
    Stop(first);
    Reset(interrupt);
    assert.equal(process.listenerCount("SIGINT"), before);
    second.values.length = 0;
    process.emit("SIGTERM", "SIGTERM");
    assert.equal(first.attempts, 2);
    assert.equal(second.values[0]?.$go$equal(SIGTERM), true);
  } finally {
    stop();
    Stop(first);
    Stop(second);
    Stop(undefined);
  }
});

test("uncatchable and foreign values do not acquire a listener by name", () => {
  const signal = new Sink();
  const before = process.listenerCount("SIGINT");
  const foreign: OsSignal = Object.assign(new ProviderError(GoString.empty), {
    String: () => SIGINT.String(),
    Signal: () => undefined,
  });
  try {
    Notify(signal, RuntimeSlice.literal<OsSignal | undefined>([new Signal(9n), undefined, foreign]));
    assert.equal(process.listenerCount("SIGINT"), before);
    assert.equal(Ignored(foreign), false);
  } finally {
    Stop(signal);
  }
});
