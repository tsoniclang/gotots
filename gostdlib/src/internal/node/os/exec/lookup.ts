import { accessSync, constants, statSync } from "node:fs";
import { isAbsolute, join } from "node:path";
import type { GoError } from "@gotots/runtime/interface-value.js";
import type { gostring } from "@gotots/gostdlib/internal/scalars.js";
import { ProviderError } from "../../../runtime/error.js";
import { WrappedProviderError } from "../../../portable/errors/tree.js";
import { fromHostString, toHostString } from "../../../portable/utf8/codec.js";

export const notFound = ProviderError.fromText("executable file not found in $PATH");
export const relativePath = ProviderError.fromText("cannot run executable found relative to current directory");

class LookupError extends WrappedProviderError {
  static readonly comparable = true;

  constructor(private readonly name: gostring, private readonly cause: GoError) {
    super(LookupError);
  }

  Error(): gostring {
    return fromHostString(`exec: ${JSON.stringify(toHostString(this.name))}: ${toHostString(this.cause.Error())}`);
  }

  Unwrap(): GoError {
    return this.cause;
  }

  override $go$format(verb: string, flags: string, precision: number | undefined): string {
    return verb === "T" ? "*exec.Error" : super.$go$format(verb, flags, precision);
  }
}

export function commandPath(name: gostring): [gostring, GoError | undefined] {
  if (name.text().includes("/")) return [name, undefined];
  const file = toHostString(name);
  const search = process.env.PATH;
  if (search && file !== "" && file !== "." && file !== "..") {
    for (const directory of search.split(":")) {
      const candidate = join(directory || ".", file);
      try {
        if (statSync(candidate).isDirectory()) continue;
        accessSync(candidate, constants.X_OK);
      } catch {
        continue;
      }
      return [
        fromHostString(candidate),
        isAbsolute(candidate) ? undefined : new LookupError(name, relativePath),
      ];
    }
  }
  return [name, new LookupError(name, notFound)];
}
