import type { GoStorageRegion } from "./memory-view.js";
import type { Pointer, uint8 } from "@tsonic/core/types.js";
import { goRegionAddress, goRegionRead, goRegionView } from "./memory-view.js";
import { GoPanic } from "./panic.js";
export class GoString {
    static readonly empty: GoString = new GoString("", 0, 0, void 0);
    declare private storage?: uint8[];
    private constructor(private readonly backing: string | GoStorageRegion<uint8>, private readonly offset: number | bigint, private readonly count: number | bigint, private readonly root: GoString | undefined) {
    }
    static fromText(value: string): GoString {
        if (value.length === 0)
            return GoString.empty;
        return new GoString(value, 0, value.length, void 0);
    }
    static fromRegion(region: GoStorageRegion<uint8> | undefined, length: number | bigint): GoString {
        if (length < 0)
            GoPanic.raiseRuntime("unsafe string length is negative");
        if (region === void 0) {
            if (length != 0)
                GoPanic.raiseRuntime("unsafe string on nil pointer");
            return GoString.empty;
        }
        return new GoString(region, 0, length, void 0);
    }
    sourceLength(): number | bigint {
        return this.count;
    }
    equals(other: GoString): boolean {
        if (this.count < other.count || this.count > other.count)
            return false;
        if (typeof this.backing === "string" && typeof other.backing === "string")
            return this.text() === other.text();
        for (let index: number | bigint = this.count > Number.MAX_SAFE_INTEGER ? 0n : 0; index < this.count; index++) {
            if (this.read(index) !== other.read(index))
                return false;
        }
        return true;
    }
    text(): string {
        if (typeof this.backing === "string") {
            if (this.root === void 0)
                return this.backing;
            const start = Number(this.offset);
            return this.backing.slice(start, start + Number(this.count));
        }
        return GoString.regionText(this.backing, this.offset, this.count);
    }
    private static regionText(region: GoStorageRegion<uint8>, offset: number | bigint, length: number | bigint): string {
        const start = BigInt(offset);
        const numericStart = Number(start);
        const numericLength = Number(length);
        let text: string = "";
        if (Number.isSafeInteger(numericStart) && (Number.isSafeInteger(numericLength) && Number.isSafeInteger(numericStart + numericLength))) {
            const chunk: uint8[] = [];
            for (let index = 0; index < numericLength; index++) {
                chunk.push(goRegionRead<uint8>(region, numericStart + index));
                if (chunk.length === 4096) {
                    text += globalThis.String.fromCharCode(...chunk);
                    chunk.length = 0;
                }
            }
            text += globalThis.String.fromCharCode(...chunk);
            return text;
        }
        for (let index = 0n; index < length; index++) {
            text += globalThis.String.fromCharCode(goRegionRead<uint8>(region, start + index));
        }
        return text;
    }
    dataRegion(): GoStorageRegion<uint8> | undefined {
        if (typeof this.backing === "string") {
            if (this.offset >= this.backing.length)
                return void 0;
            const root = this.root ?? this;
            const storage = root.storage ?? (root.storage = Array.from(this.backing, (character: string): uint8 => character.charCodeAt(0) as uint8));
            return { kind: "indexed", values: storage, offset: Number(this.offset) };
        }
        return goRegionView(this.backing, this.offset);
    }
    data(): Pointer<uint8> | undefined {
        const region = this.dataRegion();
        return region === void 0 ? void 0 : goRegionAddress(region, 0);
    }
    read(index: number | bigint): uint8 {
        if (index < 0 || index >= this.count)
            GoPanic.raiseRuntime("Go string index out of range");
        if (typeof this.backing === "string")
            return this.backing.charCodeAt(Number(this.offset) + Number(index)) as uint8;
        return goRegionRead<uint8>(this.backing, typeof this.offset === "number" && typeof index === "number" ? this.offset + index : BigInt(this.offset) + BigInt(index));
    }
    slice(low: number | bigint, high?: number | bigint): GoString {
        const start = low;
        const end = high ?? this.count;
        if (start < 0 || (end < start || end > this.count))
            GoPanic.raiseRuntime("Go string slice bounds out of range");
        return new GoString(this.backing, typeof this.offset === "number" && typeof start === "number" ? this.offset + start : BigInt(this.offset) + BigInt(start), typeof end === "number" && typeof start === "number" ? end - start : BigInt(end) - BigInt(start), typeof this.backing === "string" ? this.root ?? this : void 0);
    }
    declare private readonly then?: never;
}
