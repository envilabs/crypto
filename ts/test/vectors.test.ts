import { describe, expect, test } from "bun:test";
import { ml_kem768_x25519 as xwing } from "@noble/post-quantum/hybrid.js";
import vectors from "../../vectors/v1.json" with { type: "json" };
import { DEFAULT_COST, decrypt, deriveKey, encrypt, keyFromPassword, newKey, newKeyPair, newSalt, open, publicKeyOf, seal } from "../src/index.ts";

const bytes = (hex: string) => new Uint8Array(Buffer.from(hex, "hex"));
const hex = (b: Uint8Array) => Buffer.from(b).toString("hex");
const text = (s: string) => new TextEncoder().encode(s);
const flip = (b: Uint8Array, at: number) => b.map((byte, i) => (i === at ? byte ^ 1 : byte));

describe("shared vectors", () => {
  test("X-Wing", () => {
    for (const v of vectors.xwing) {
      expect(hex(publicKeyOf(bytes(v.privateKey)))).toBe(v.publicKey);
      expect(hex(xwing.decapsulate(bytes(v.ciphertext), bytes(v.privateKey)))).toBe(v.sharedSecret);
    }
  });
  test("derived keys", () => {
    for (const v of vectors.derive) expect(hex(deriveKey(bytes(v.secret), v.purpose))).toBe(v.key);
  });
  test("passwords", async () => {
    for (const v of vectors.password) expect(hex(await keyFromPassword(v.password, bytes(v.salt), v.cost))).toBe(v.key);
  }, 60_000);
  test("boxes made by every language open", async () => {
    for (const v of vectors.encrypt) expect(hex(await decrypt(bytes(v.key), bytes(v.box), v.context))).toBe(v.plaintext);
    for (const v of vectors.seal) expect(hex(await open(bytes(v.privateKey), bytes(v.box), v.context))).toBe(v.plaintext);
  });
  test("bad public keys and boxes are refused", async () => {
    for (const v of vectors.badPublicKeys) await expect(seal(bytes(v.publicKey), text("x"), "c")).rejects.toThrow("isn't valid");
    for (const v of vectors.badBoxes) await expect(open(bytes(v.privateKey), bytes(v.box), v.context)).rejects.toThrow("can't open");
  });
});

describe("a changed box never opens", () => {
  test("encrypt", async () => {
    const key = newKey(), box = await encrypt(key, text("hello"), "c");
    expect(await decrypt(key, box, "c")).toEqual(text("hello"));
    for (let at = 0; at < box.length; at++) await expect(decrypt(key, flip(box, at), "c")).rejects.toThrow("can't open");
    for (let n = 0; n < box.length; n++) await expect(decrypt(key, box.slice(0, n), "c")).rejects.toThrow("can't open");
    await expect(decrypt(newKey(), box, "c")).rejects.toThrow("can't open");
    await expect(decrypt(key, box, "d")).rejects.toThrow("can't open");
  });
  test("seal", async () => {
    const pair = newKeyPair(), box = await seal(pair.publicKey, text("hello"), "c");
    expect(await open(pair.privateKey, box, "c")).toEqual(text("hello"));
    // One byte in the header, the ML-KEM half, the X25519 half, the nonce, the ciphertext and the tag.
    for (const at of [0, 8, 1095, 1096, 1127, 1128, 1140, box.length - 1]) {
      await expect(open(pair.privateKey, flip(box, at), "c")).rejects.toThrow("can't open");
    }
    for (const n of [0, 7, 8, 1127, 1128, 1155, box.length - 1]) await expect(open(pair.privateKey, box.slice(0, n), "c")).rejects.toThrow("can't open");
    await expect(open(newKeyPair().privateKey, box, "c")).rejects.toThrow("can't open");
    await expect(open(pair.privateKey, box, "d")).rejects.toThrow("can't open");
  });
});

test("wrong arguments are refused", async () => {
  const pair = newKeyPair();
  await expect(encrypt(newKey(), text("x"), "")).rejects.toThrow("context must not be empty");
  await expect(encrypt(newKey(), text("x"), "\ud800")).rejects.toThrow("valid Unicode");
  await expect(encrypt(new Uint8Array(16), text("x"), "c")).rejects.toThrow("key must be 32 bytes");
  await expect(seal(pair.publicKey, text("x"), "")).rejects.toThrow("context must not be empty");
  await expect(seal(pair.publicKey.slice(1), text("x"), "c")).rejects.toThrow("public key must be 1216 bytes");
  await expect(open(pair.privateKey.slice(1), new Uint8Array(), "c")).rejects.toThrow("private key must be 32 bytes");
  expect(() => deriveKey(text("too short"), "p")).toThrow("at least 16 bytes");
  expect(() => deriveKey(newKey(), "")).toThrow("purpose must not be empty");
  await expect(keyFromPassword("", newSalt())).rejects.toThrow("password must not be empty");
  await expect(keyFromPassword("p", new Uint8Array(8))).rejects.toThrow("salt must be 16 bytes");
  for (const cost of [{ memory: 1024 }, { passes: 1 }, { passes: 11 }, { parallelism: 0 }, { memory: 2 ** 21 }]) {
    await expect(keyFromPassword("p", newSalt(), { ...DEFAULT_COST, ...cost })).rejects.toThrow("must be from");
  }
});
