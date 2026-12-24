// Encrypt to someone's public key, so only their private key opens it: X-Wing, then AES-256-GCM.
// X-Wing is X25519 and ML-KEM-768 together. An attacker has to break both.
// A sealed box is: header (8 bytes), X-Wing ciphertext (1120 bytes), then a box from encrypt.

import { ml_kem768_x25519 as xwing } from "@noble/post-quantum/hybrid.js";
import { hkdf } from "@noble/hashes/hkdf.js";
import { sha256 } from "@noble/hashes/sha2.js";
import { checkLength, concat, randomBytes, utf8 } from "./bytes.ts";
import { cannotOpen, decrypt, encrypt } from "./encrypt.ts";

const PRIVATE_KEY = 32;
const PUBLIC_KEY = 1216;
const CIPHERTEXT = 1120;
const HEADER = utf8("envi-xw1", "header");
const PURPOSE = utf8("envi/seal/v2", "purpose");

export type KeyPair = { privateKey: Uint8Array<ArrayBuffer>; publicKey: Uint8Array<ArrayBuffer> };

export function newKeyPair(): KeyPair {
  const privateKey = randomBytes(PRIVATE_KEY);
  return { privateKey, publicKey: publicKeyOf(privateKey) };
}

export function publicKeyOf(privateKey: Uint8Array): Uint8Array<ArrayBuffer> {
  checkLength(privateKey, PRIVATE_KEY, "private key");
  return new Uint8Array(xwing.keygen(new Uint8Array(privateKey)).publicKey);
}

// seal doesn't say who sent the box: anyone with the public key can make one.
export async function seal(publicKey: Uint8Array, plaintext: Uint8Array, context: string): Promise<Uint8Array<ArrayBuffer>> {
  checkLength(publicKey, PUBLIC_KEY, "public key");
  const recipient = new Uint8Array(publicKey);
  let sent;
  try {
    sent = xwing.encapsulate(recipient);
  } catch {
    throw new Error("public key isn't valid");
  }
  const key = boxKey(sent.sharedSecret, sent.cipherText, recipient);
  return concat(HEADER, sent.cipherText, await encrypt(key, plaintext, context));
}

export async function open(privateKey: Uint8Array, box: Uint8Array, context: string): Promise<Uint8Array<ArrayBuffer>> {
  checkLength(privateKey, PRIVATE_KEY, "private key");
  utf8(context, "context");
  if (box.length < HEADER.length + CIPHERTEXT || !HEADER.every((byte, i) => box[i] === byte)) throw cannotOpen();
  const pair = xwing.keygen(new Uint8Array(privateKey));
  const ciphertext = box.slice(HEADER.length, HEADER.length + CIPHERTEXT);
  let shared;
  try {
    shared = xwing.decapsulate(ciphertext, pair.secretKey);
  } catch {
    throw cannotOpen();
  }
  return decrypt(boxKey(shared, ciphertext, pair.publicKey), box.subarray(HEADER.length + CIPHERTEXT), context);
}

// The key depends on everything that was exchanged, not only on the shared secret.
const boxKey = (shared: Uint8Array, ciphertext: Uint8Array, publicKey: Uint8Array) =>
  hkdf(sha256, shared, concat(ciphertext, publicKey), PURPOSE, 32);
