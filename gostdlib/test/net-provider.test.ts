import { GoString } from "@gotots/runtime/string-value.js";
import assert from "node:assert/strict";
import test from "node:test";

import { spawnSync } from "node:child_process";
import { mkdtempSync, existsSync, rmdirSync } from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import { Listen, state } from "../src/net.js";
import { state as io } from "../src/io.js";
import { ModeCharDevice, ModeDevice, ModeSocket } from "../src/io/fs.js";
import { Stat, state as os } from "../src/os.js";
import { Now, Time } from "../src/time.js";

test("Unix listeners own the socket and retain accepted half-closed streams", (): void => {
  const directory = mkdtempSync(join(tmpdir(), "gotots-listener-"));
  const path = join(directory, "socket");
  const network = GoString.fromText("unix");
  const address = GoString.fromText(path);
  const [listener, failure] = Listen(network, address);
  assert.ok(listener, failure?.Error().text());
  try {
    assert.equal(listener.Addr()?.String().text(), path);
    assert.equal(Stat(address)[0]?.Mode().Type().value, ModeSocket.value);
    assert.equal(Stat(GoString.fromText("/dev/null"))[0]?.Mode().Type().value, ModeDevice.value | ModeCharDevice.value);
    assert.ok(Listen(network, address)[1]);
    const peer = spawnSync(process.execPath, ["-e",
      'require("node:net").connect(process.argv[1]).end(Buffer.from([5, 0, 255])).unref()',
      path,
    ], { timeout: 10000 });
    assert.equal(peer.status, 0, peer.stderr.toString());
    const [connection, acceptError] = listener.Accept();
    assert.ok(connection, acceptError?.Error().text());
    assert.equal(listener.Close(), undefined);
    assert.equal(existsSync(path), false);
    assert.equal(listener.Close(), state.ErrClosed);
    assert.equal(listener.Accept()[1], state.ErrClosed);
    const buffer = RuntimeSlice.make(3, null, 0);
    assert.equal(connection.SetReadDeadline(Now()), undefined);
    assert.equal(connection.Read(buffer)[1], os.ErrDeadlineExceeded);
    assert.equal(connection.SetDeadline(new Time()), undefined);
    assert.deepEqual(connection.Read(buffer), [3n, undefined]);
    assert.deepEqual([buffer.get(0), buffer.get(1), buffer.get(2)], [5, 0, 255]);
    assert.equal(connection.Read(buffer)[1], io.EOF);
    assert.equal(connection.Close(), undefined);
    assert.equal(connection.Close(), state.ErrClosed);
  } finally {
    listener.Close();
    rmdirSync(directory);
  }
});
