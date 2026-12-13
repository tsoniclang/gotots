import type { GoString } from "./string-value.js";
export abstract class GoInterfaceValue {
    $go$generated?(): GoInterfaceValue;
    $go$assignError?(failure: GoInterfaceValue): boolean | undefined;
    $go$sliceLength?(): number;
    $go$sliceSwap?(left: number, right: number): void;
    abstract readonly $go$type: {
        readonly comparable: boolean;
    };
    abstract readonly $go$methods: ReadonlySet<object>;
    abstract $go$implements(contract: readonly object[]): boolean;
    abstract $go$equal(other: GoInterfaceValue): boolean;
    abstract $go$hash(): number;
    abstract readonly $go$formatString: boolean;
    abstract $go$format(verb: string, flags: string, precision: number | undefined): string;
    declare private readonly then?: never;
}
export const GoErrorMethodToken: object = Object.freeze({});
export const GoRuntimeErrorMethodToken: object = Object.freeze({});
export interface GoError extends GoInterfaceValue {
    Error(): GoString;
}
