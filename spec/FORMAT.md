# Format

Version 1. The TypeScript, Go and Rust packages all write and read exactly this. `vectors/v1.json` has examples that
every package must pass.

Until 1.0 this may still change. After 1.0, every later version must keep opening version 1.

## Terms

- `a || b` is a followed by b.
- Text is UTF-8. Broken Unicode is refused, never repaired.
- **Context** is text that says what a box is for, such as `myapp|note|42`. It is needed to open the box, and isn't
  stored in it. It isn't secret. It must not be empty.

## Encrypt: one shared key

```
box = nonce (12 random bytes) || AES-256-GCM(key, nonce, plaintext, additional data = context)
```

The last 16 bytes are the tag. A box is 28 bytes longer than its plaintext.

**Limit:** the nonce is random, so use one key for at most 2^32 boxes (about four billion). Then make a new key.

## Derive: one key into many

```
key = HKDF-SHA-256(input = secret, salt = none, info = purpose, length = 32)
```

The secret is at least 16 bytes.

## Password into a key

```
key = Argon2id(NFC(password), salt (16 random bytes), memory, passes, parallelism, version 0x13, length = 32)
```

| | Lowest, and the default | Highest |
|---|---:|---:|
| Memory, KiB | 65,536 | 1,048,576 |
| Passes | 3 | 10 |
| Parallelism | 1 | 4 |

Both limits protect a client that gets these numbers from a server: from weak settings, and from settings that hang it.

## Seal: someone's public key

The private key is 32 random bytes. The public key is the 1,216-byte X-Wing public key made from it, as in
[draft-connolly-cfrg-xwing-kem-11](https://datatracker.ietf.org/doc/draft-connolly-cfrg-xwing-kem/).

```
(ciphertext, shared) = X-Wing encapsulate(public key)
box key              = HKDF-SHA-256(input = shared, salt = ciphertext || public key, info = "envi/seal/v2", length = 32)
sealed box           = "envi-xw1" || ciphertext (1,120 bytes) || encrypt(box key, plaintext, context)
```

A sealed box is 1,156 bytes longer than its plaintext.

A public key is refused when its ML-KEM half has a number outside the allowed range, or its X25519 half would give
everyone the same secret. A ciphertext whose X25519 half does that is refused too.

`envi-xw1` and `envi/seal/v2` are fixed names for this format, for every app that uses it. To keep apps apart, start the
context with your app's name. The `v2` is there because Envi's first format, X25519 alone, was `v1`. This library
never had that one.

## Errors

A wrong key, a wrong context, a changed box and a shortened box all give the same error. Telling them apart would help
an attacker more than it helps you.

## What it doesn't do

- **Say who sealed a box.** Anyone with a public key can seal to it.
- **Hide lengths.** Anyone can see how long the plaintext is.
- **Protect old boxes after a private key leaks.** Whoever has the key opens every box sealed to it.
- **Stop replays.** An old box still opens. Put a version or a counter in the context if that matters.
