import {
  GoErrorMethodToken,
  type GoError,
} from "@gotots/runtime/interface-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import { RuntimeSlice } from "@gotots/runtime/slice.js";
import { GoString } from "@gotots/runtime/string-value.js";

import { ProviderInterfaceValue } from "../io/value.js";

export abstract class WrappedProviderError extends ProviderInterfaceValue implements GoError {
  override readonly $go$methods: ReadonlySet<object> = new Set<object>([
    GoErrorMethodToken,
  ]);

  protected constructor(typeIdentity: { readonly comparable: boolean }) {
    super(typeIdentity);
  }

  abstract Error(): GoString;

  abstract Unwrap(): GoError | undefined;

  override $go$format(verb: string, _flags: string, _precision: number | undefined): string {
    if (verb === "T") {
      return "*fmt.wrapError";
    }
    const message = this.Error().text();
    return verb === "q" ? JSON.stringify(message) : message;
  }
}

const messageWrappedErrorType = Object.freeze({ comparable: true });

export class MessageWrappedError extends WrappedProviderError {
  readonly #message: GoString;

  constructor(
    message: string,
    private readonly cause: GoError,
  ) {
    super(messageWrappedErrorType);
    this.#message = GoString.fromText(message);
  }

  Error(): GoString {
    return this.#message;
  }

  Unwrap(): GoError {
    return this.cause;
  }
}

export abstract class MultipleCauses extends ProviderInterfaceValue implements GoError {
  override readonly $go$methods: ReadonlySet<object> = new Set<object>([GoErrorMethodToken]);

  protected constructor(
    identity: { readonly comparable: boolean },
    private readonly causes: RuntimeSlice<GoError | undefined>,
  ) {
    super(identity);
  }

  abstract Error(): GoString;

  Unwrap(): RuntimeSlice<GoError | undefined> {
    return this.causes;
  }

  override $go$format(verb: string, _flags: string, _precision: number | undefined): string {
    if (verb === "T") {
      return this instanceof JoinedError ? "*errors.joinError" : "*fmt.wrapErrors";
    }
    const text = this.Error().text();
    return verb === "q" ? JSON.stringify(text) : text;
  }
}

export class MessageWrappedErrors extends MultipleCauses {
  static readonly comparable = true;
  readonly #message: GoString;

  constructor(message: string, causes: readonly GoError[]) {
    super(MessageWrappedErrors, RuntimeSlice.literal(causes.slice()));
    this.#message = GoString.fromText(message);
  }

  Error(): GoString {
    return this.#message;
  }
}

export class JoinedError extends MultipleCauses {
  static readonly comparable = true;

  constructor(causes: GoError[]) {
    super(JoinedError, RuntimeSlice.literal(causes));
  }

  Error(): GoString {
    const causes = this.Unwrap();
    const messages: string[] = [];
    for (let index = 0; index < causes.length; index++) {
      const cause = causes.get(index) ?? GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
      const message = cause.Error();
      if (causes.length === 1) {
        return message;
      }
      messages.push(message.text());
    }
    return GoString.fromText(messages.join("\n"));
  }
}
