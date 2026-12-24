# Security

**This library has not had an outside security review.** It is version 0.x for that reason. Please read
[what it doesn't do](spec/FORMAT.md#what-it-doesnt-do) before using it for something important.

It writes no algorithms of its own. It uses:

| | Argon2id | HKDF | AES-256-GCM | X-Wing |
|---|---|---|---|---|
| TypeScript | `@noble/hashes` | `@noble/hashes` | Web Crypto | `@noble/post-quantum` |
| Go | `golang.org/x/crypto` | standard library | standard library | ML-KEM and X25519 from the standard library, joined in `go/xwing.go` |
| Rust | `argon2` | `hkdf` | `aes-gcm` | `x-wing` |

`@noble/post-quantum` hasn't had an independent audit, by its authors' own account.

JavaScript can't promise that a key is wiped from memory, or that code takes the same time for every key. The Rust
package wipes keys when they are dropped. The Go package doesn't.

## Reporting a problem

Please don't open a public issue. Use "Report a vulnerability" on the repository's Security tab.
