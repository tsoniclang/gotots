import { GoMapHash } from "@gotots/runtime/map.js";

import { Seed, seedRepresentation, seedRepresentationAssign } from "../portable/hash/maphash.js";

export type SeedStorage = Seed;

export class SeedOperations {
  static $zero(): Seed {
    return new Seed();
  }

  static $copy(source: Seed): Seed {
    const target = new Seed();
    seedRepresentationAssign(target, source);
    return target;
  }

  static $assign(target: Seed, source: Seed): void {
    seedRepresentationAssign(target, source);
  }

  static $equal(left: Seed, right: Seed): boolean {
    return seedRepresentation(left) === seedRepresentation(right);
  }

  static $hash(source: Seed): number {
    return GoMapHash.bigint(seedRepresentation(source));
  }

  static $storageOf(source: Seed): SeedStorage {
    return source;
  }

  static $fromStorage(source: SeedStorage): Seed {
    return source;
  }
}
