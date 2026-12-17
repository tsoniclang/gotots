import type { GoError } from "@gotots/runtime/interface-value.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { int, uint8 } from "@gotots/gostdlib/internal/scalars.js";

import type { DirEntry, File, FileInfo } from "../../../io/fs.js";
import { hostInteger } from "../../host-integer.js";
import { goInterfaceEqual } from "../../runtime/interface.js";
import { ProviderInterfaceValue } from "./value.js";

export function readOpenedFile(
  file: File,
  eof: GoError | undefined,
): [RuntimeSlice<uint8>, GoError | undefined] {
  try {
    const [info, statFailure] = file.Stat();
    const size = statFailure === undefined && info !== undefined ? hostInteger(info.Size()) : 0;
    let data = RuntimeSlice.make<uint8>(0, size + 1, 0);
    for (;;) {
      const used = data.length;
      if (used === data.capacity) data = data.appendOne(0, 0);
      const [count, failure] = file.Read(data.slice(used, data.capacity, null));
      data = data.slice(0, used + hostInteger(count), null);
      if (failure !== undefined) {
        return [data, goInterfaceEqual(failure, eof) ? undefined : failure];
      }
    }
  } finally {
    file.Close();
  }
}

const directoryFileType = Object.freeze({ comparable: true });

export abstract class DirectoryFile extends ProviderInterfaceValue implements File {
  protected constructor(type: { readonly comparable: boolean } = directoryFileType) {
    super(type);
  }

  abstract Close(): GoError | undefined;

  abstract Read(buffer: RuntimeSlice<uint8>): [int, GoError | undefined];

  abstract Stat(): [FileInfo | undefined, GoError | undefined];

  abstract ReadDir(count: int): [
    RuntimeSlice<DirEntry | undefined>,
    GoError | undefined,
  ];
}
