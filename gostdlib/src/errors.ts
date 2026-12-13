import type { GoError, GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { bool, gostring } from "@gotots/gostdlib/internal/scalars.js";

import {
  ErrorsAsDirect,
  AsProviderErrorIsDirect,
  AsProviderErrorUnwrapDirect,
  AsProviderErrorUnwrapManyDirect,
} from "./internal/facets/provider-error.js";
import { JoinedError } from "./internal/portable/errors/tree.js";
import { unsupported } from "./internal/portable/errors/sentinel.js";
import { ProviderError } from "./internal/runtime/error.js";
import { sliceValues } from "./internal/runtime/slice.js";

export const state: {
  ErrUnsupported: GoError;
} = {
  ErrUnsupported: unsupported,
};

export function New(text: gostring): GoError {
  return new ProviderError(text);
}

export function Join(failures: RuntimeSlice<GoError | undefined>): GoError | undefined {
  const causes: GoError[] = [];
  for (let index = 0; index < failures.length; index++) {
    const failure = failures.get(index);
    if (failure !== undefined) {
      causes.push(failure);
    }
  }
  return causes.length === 0 ? undefined : new JoinedError(causes);
}

export function Unwrap(failure: GoError | undefined): GoError | undefined {
  if (failure === undefined) {
    return undefined;
  }
  return AsProviderErrorUnwrapDirect(failure)?.Unwrap();
}

export function Is(failure: GoError | undefined, target: GoError | undefined): bool {
  if (failure === undefined || target === undefined) {
    return failure === target;
  }
  if (target.$go$type.comparable && failure.$go$equal(target)) {
    return true;
  }
  const custom = AsProviderErrorIsDirect(failure);
  if (custom !== undefined && custom.Is(target)) {
    return true;
  }
  const direct = AsProviderErrorUnwrapDirect(failure);
  if (direct !== undefined) {
    return Is(direct.Unwrap(), target);
  }
  const many = AsProviderErrorUnwrapManyDirect(failure);
  if (many !== undefined) {
    return sliceValues(many.Unwrap()).some((cause) => Is(cause, target));
  }
  return false;
}

function noGeneratedMethod(_value: GoInterfaceValue | undefined): _value is never {
  return false;
}

export function As(failure: GoError | undefined, target: GoInterfaceValue | undefined): bool {
  return ErrorsAsDirect(failure, target, noGeneratedMethod, noGeneratedMethod, noGeneratedMethod);
}

export function AsType<E>(
  failure: GoError | undefined,
): [E, bool] {
  return GoPanic.raiseRuntime("errors.AsType requires a generated generic specialization");
}
