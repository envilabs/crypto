# Envi Crypto

Post-quantum encryption that is hard to misuse, and small enough to read in an afternoon. The same bytes in **TypeScript**,
**Go** and **Rust**.

And a course: [learn cryptography from the ground up](learn/), in twelve short chapters.

> **Version 0.1, and not reviewed by an outside expert yet.** The format may still change before 1.0. Read
> [SECURITY.md](SECURITY.md) first.

## What it does

| | |
|---|---|
| `seal`, `open` | Encrypt to someone's public key. X25519 and ML-KEM-768 together (X-Wing), so an attacker must break both |
| `encrypt`, `decrypt` | Encrypt with one shared key. AES-256-GCM |
| `deriveKey` | One strong key into many. HKDF-SHA-256 |
| `keyFromPassword` | A password into a key. Argon2id |

There are no algorithms to choose, so there's no wrong choice. Each box is tied to a **context**, such as `myapp|note|42`,
so that nobody can move it somewhere else. A changed box never opens.

## Use it

It isn't on npm or crates.io yet. Install version 0.1.0 from GitHub:

```bash
bun add https://github.com/envilabs/crypto/releases/download/v0.1.0/envilabs-crypto-0.1.0.tgz   # TypeScript
go get github.com/envilabs/crypto/go@v0.1.0                                                      # Go
cargo add envi-crypto --git https://github.com/envilabs/crypto --tag v0.1.0                      # Rust
```

**TypeScript**

```ts
import { newKeyPair, open, seal } from "@envilabs/crypto";

const ben = newKeyPair();
const box = await seal(ben.publicKey, new TextEncoder().encode("hello"), "myapp|greeting");
const message = await open(ben.privateKey, box, "myapp|greeting");
```

**Go**

```go
import envicrypto "github.com/envilabs/crypto/go"

private, public, err := envicrypto.NewKeyPair()
box, err := envicrypto.Seal(public, []byte("hello"), "myapp|greeting")
message, err := envicrypto.Open(private, box, "myapp|greeting")
```

**Rust**

```rust
let (private_key, public_key) = envi_crypto::new_key_pair()?;
let sealed = envi_crypto::seal(&public_key, b"hello", "myapp|greeting")?;
let message = envi_crypto::open(&private_key[..], &sealed, "myapp|greeting")?;
```

A box made in one language opens in the others.

## Sizes

| | Bytes |
|---|---:|
| Private key | 32 |
| Public key | 1,216 |
| Sealed box | the message + 1,156 |
| Encrypted box | the message + 28 |

## When to use something else

- **Encrypting files:** [age](https://age-encryption.org) is made for that.
- **You need signatures, streaming or key management:** look at [libsodium](https://doc.libsodium.org) or
  [Tink](https://developers.google.com/tink). They are older, larger and far more tested.
- **You need a library that has been audited.** This one hasn't.

## Layout

| | |
|---|---|
| [spec/FORMAT.md](spec/FORMAT.md) | Every byte of the format, and what it doesn't protect |
| [vectors/v1.json](vectors/v1.json) | Examples that all three packages must pass |
| [ts](ts/), [go](go/), [rust](rust/) | The packages. Same file names, same functions, so you can read them side by side |
| [learn](learn/) | The course |

`make test` runs everything. You need Bun, Go 1.26 and Rust 1.92, or newer.

## Licence

MIT
