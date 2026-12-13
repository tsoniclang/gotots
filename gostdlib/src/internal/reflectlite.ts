import type { GoInterfaceValue } from "@gotots/runtime/interface-value.js";
import { GoPanic } from "@gotots/runtime/panic.js";
import type { int } from "./scalars.js";
import { hostInteger, integerFromHost } from "./host-integer.js";

export class Value {
  constructor(private readonly box: GoInterfaceValue | undefined) {}

  Len(): int {
    const length = this.box?.$go$sliceLength?.();
    if (length === undefined) GoPanic.raiseRuntime("reflect: call of reflect.Value.Len on non-slice Value");
    return integerFromHost(length);
  }
}

export function ValueOf(source: GoInterfaceValue | undefined): Value {
  return new Value(source);
}

export function Swapper(source: GoInterfaceValue | undefined): (left: int, right: int) => void {
  if (source?.$go$sliceSwap === undefined) GoPanic.raiseRuntime("reflect: call of Swapper on non-slice Value");
  const slice = source;
  return (left, right) => {
    if (slice.$go$sliceSwap === undefined) GoPanic.raiseRuntime("reflect: missing slice swap");
    slice.$go$sliceSwap(hostInteger(left), hostInteger(right));
  };
}
