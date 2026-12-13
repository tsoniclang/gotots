import type { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import { GoPanic, type GoRecovery } from "@gotots/runtime/panic.js";
import type { RuntimeSlice } from "@gotots/runtime/slice.js";
import type { bool, gostring } from "@gotots/gostdlib/internal/scalars.js";

import {
  MultipleCauses,
  WrappedProviderError,
} from "../portable/errors/tree.js";
import { ErrnoError } from "../portable/syscall/errno.js";
import type { InterfaceGuard } from "./provider-support.js";

export interface ProviderErrorInterface extends GoInterfaceValue {
  Error(): gostring;
}

export interface ProviderErrorIsDirect extends GoInterfaceValue {
  Is(
    target: ProviderErrorInterface | undefined,
    recovery?: GoRecovery,
  ): bool;
}

export interface ProviderErrorAsDirect extends GoInterfaceValue {
  As(target: GoInterfaceValue | undefined, recovery?: GoRecovery): bool;
}

export interface ProviderErrorUnwrapDirect extends GoInterfaceValue {
  Unwrap(recovery?: GoRecovery): ProviderErrorInterface | undefined;
}

export interface ProviderErrorUnwrapManyDirect extends GoInterfaceValue {
  Unwrap(
    recovery?: GoRecovery,
  ): RuntimeSlice<ProviderErrorInterface | undefined>;
}

export function AsProviderErrorIsDirect(
  value: ProviderErrorInterface,
): ProviderErrorIsDirect | undefined {
  return value instanceof ErrnoError ? value : undefined;
}

export function AsProviderErrorUnwrapDirect(
  value: ProviderErrorInterface,
): ProviderErrorUnwrapDirect | undefined {
  return value instanceof WrappedProviderError ? value : undefined;
}

export function AsProviderErrorUnwrapManyDirect(
  value: ProviderErrorInterface,
): ProviderErrorUnwrapManyDirect | undefined {
  return value instanceof MultipleCauses ? value : undefined;
}

function matches(
  failure: ProviderErrorInterface | undefined,
  test: (current: ProviderErrorInterface) => bool,
  isUnwrap: InterfaceGuard<ProviderErrorUnwrapDirect>,
  isUnwrapMany: InterfaceGuard<ProviderErrorUnwrapManyDirect>,
): bool {
  let current = failure;
  while (current !== undefined) {
    if (test(current)) {
      return true;
    }
    const direct = AsProviderErrorUnwrapDirect(current) ?? (isUnwrap(current) ? current : undefined);
    if (direct !== undefined) {
      current = direct.Unwrap();
      continue;
    }
    const many = AsProviderErrorUnwrapManyDirect(current) ?? (isUnwrapMany(current) ? current : undefined);
    if (many !== undefined) {
      const causes = many.Unwrap();
      for (let index = 0; index < causes.length; index++) {
        if (matches(causes.get(index), test, isUnwrap, isUnwrapMany)) {
          return true;
        }
      }
    }
    return false;
  }
  return false;
}

export function ErrorsIsDirect(
  failure: ProviderErrorInterface | undefined,
  target: ProviderErrorInterface | undefined,
  isCustom: InterfaceGuard<ProviderErrorIsDirect>,
  isUnwrap: InterfaceGuard<ProviderErrorUnwrapDirect>,
  isUnwrapMany: InterfaceGuard<ProviderErrorUnwrapManyDirect>,
): bool {
  if (failure === undefined || target === undefined) {
    return failure === target;
  }
  return matches(failure, (current) => {
    if (target.$go$type.comparable && current.$go$equal(target)) {
      return true;
    }
    const custom = AsProviderErrorIsDirect(current);
    return custom !== undefined ? custom.Is(target) : isCustom(current) && current.Is(target);
  }, isUnwrap, isUnwrapMany);
}

export function ErrorsAsDirect(
  failure: ProviderErrorInterface | undefined,
  target: GoInterfaceValue | undefined,
  isCustom: InterfaceGuard<ProviderErrorAsDirect>,
  isUnwrap: InterfaceGuard<ProviderErrorUnwrapDirect>,
  isUnwrapMany: InterfaceGuard<ProviderErrorUnwrapManyDirect>,
): bool {
  if (failure === undefined) {
    return false;
  }
  if (target === undefined) {
    return GoPanic.raiseRuntime("errors: target cannot be nil");
  }
  return matches(failure, (current) => {
    const assigned = target.$go$assignError?.(current);
    if (assigned === undefined) {
      return GoPanic.raiseRuntime("errors: target must be a non-nil pointer");
    }
    return assigned || (isCustom(current) && current.As(target));
  }, isUnwrap, isUnwrapMany);
}

export function ErrorsUnwrapDirect(
  failure: ProviderErrorInterface | undefined,
  isUnwrap: InterfaceGuard<ProviderErrorUnwrapDirect>,
): ProviderErrorInterface | undefined {
  if (failure === undefined) {
    return undefined;
  }
  const direct = AsProviderErrorUnwrapDirect(failure);
  return direct !== undefined
    ? direct.Unwrap()
    : isUnwrap(failure) ? failure.Unwrap() : undefined;
}
