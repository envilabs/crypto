// A password into a key: Argon2id. Slow and memory-hungry on purpose, so guessing is expensive.

import { argon2idAsync } from "@noble/hashes/argon2.js";
import { checkLength, randomBytes, utf8 } from "./bytes.ts";

const SALT = 16;

// Memory is in KiB.
export type Cost = { memory: number; passes: number; parallelism: number };

// Also the lowest cost accepted, so a server can't ask a client for something weaker.
export const DEFAULT_COST: Readonly<Cost> = { memory: 65536, passes: 3, parallelism: 1 };
// The highest, so a server can't make a client hang.
const MAX_COST: Readonly<Cost> = { memory: 1048576, passes: 10, parallelism: 4 };

// newSalt makes a salt. Store it beside the account: it isn't secret, but each password needs its own.
export const newSalt = (): Uint8Array<ArrayBuffer> => randomBytes(SALT);

// keyFromPassword turns a password into a 32-byte key. The password is normalised to NFC first, so "é" gives
// the same key on every keyboard. Store the salt and the cost: both are needed to make the key again.
export async function keyFromPassword(password: string, salt: Uint8Array, cost: Cost = DEFAULT_COST): Promise<Uint8Array<ArrayBuffer>> {
  checkLength(salt, SALT, "salt");
  for (const name of ["memory", "passes", "parallelism"] as const) {
    const value = cost[name];
    if (!Number.isInteger(value) || value < DEFAULT_COST[name] || value > MAX_COST[name]) {
      throw new Error(`${name} must be from ${DEFAULT_COST[name]} to ${MAX_COST[name]}`);
    }
  }
  const key = await argon2idAsync(utf8(password.normalize("NFC"), "password"), salt, {
    m: cost.memory, t: cost.passes, p: cost.parallelism, dkLen: 32,
  });
  return new Uint8Array(key);
}
