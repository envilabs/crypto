// One key into many: HKDF-SHA-256.

import { hkdf } from "@noble/hashes/hkdf.js";
import { sha256 } from "@noble/hashes/sha2.js";
import { utf8 } from "./bytes.ts";

// deriveKey makes a 32-byte key for one purpose, such as "myapp/files/v1". Another purpose gives an unrelated
// key. The secret must already be hard to guess: a random key or token. For a password use keyFromPassword.
export function deriveKey(secret: Uint8Array, purpose: string): Uint8Array<ArrayBuffer> {
  if (secret.length < 16) throw new Error("secret must be at least 16 bytes");
  return new Uint8Array(hkdf(sha256, secret, undefined, utf8(purpose, "purpose"), 32));
}
