// Encrypt with one shared key: AES-256-GCM.
// A box is: nonce (12 bytes), ciphertext, tag (16 bytes).

import { checkLength, concat, randomBytes, utf8 } from "./bytes.ts";

const KEY = 32;
const NONCE = 12;
const TAG = 16;

export const newKey = (): Uint8Array<ArrayBuffer> => randomBytes(KEY);

// encrypt locks plaintext. The context says what the box is for, such as "notes|user-7|note-12". It is not
// secret and not stored in the box. The same context is needed to open it, so a box can't be moved elsewhere.
export async function encrypt(key: Uint8Array, plaintext: Uint8Array, context: string): Promise<Uint8Array<ArrayBuffer>> {
  const bound = utf8(context, "context");
  const nonce = randomBytes(NONCE);
  const sealed = await crypto.subtle.encrypt(
    { name: "AES-GCM", iv: nonce, additionalData: bound }, await aesKey(key, "encrypt"), new Uint8Array(plaintext),
  );
  return concat(nonce, new Uint8Array(sealed));
}

// decrypt throws the same error for a wrong key, a wrong context and a changed box.
export async function decrypt(key: Uint8Array, box: Uint8Array, context: string): Promise<Uint8Array<ArrayBuffer>> {
  const bound = utf8(context, "context");
  const aes = await aesKey(key, "decrypt");
  if (box.length < NONCE + TAG) throw cannotOpen();
  try {
    const plaintext = await crypto.subtle.decrypt(
      { name: "AES-GCM", iv: box.slice(0, NONCE), additionalData: bound }, aes, box.slice(NONCE),
    );
    return new Uint8Array(plaintext);
  } catch {
    throw cannotOpen();
  }
}

export const cannotOpen = () => new Error("can't open: wrong key, wrong context, or the box was changed");

function aesKey(key: Uint8Array, use: "encrypt" | "decrypt") {
  checkLength(key, KEY, "key");
  return crypto.subtle.importKey("raw", new Uint8Array(key), "AES-GCM", false, [use]);
}
