# Learn cryptography, from the ground up

Twelve short chapters, from ciphers you can break by hand to the post-quantum encryption in this library. For developers who know a
little programming. You need no maths beyond school.

Each chapter has:

- a plain explanation
- a program to run
- an exercise with a test that fails until you solve it
- interview questions with answers
- a 30-second version, for when someone asks

## Start

You need [Go](https://go.dev/dl/) 1.26 or newer. Go, because the code is easy to read and nearly everything is in its standard
library.

```bash
cd learn
go run ./01-what-encryption-promises
go test ./01-what-encryption-promises/exercise
```

The test fails. Open `exercise/exercise.go` and make it pass. When you're done, or truly stuck, look at `answer.go`. To run
the test against the answer, add `-tags answer`.

## Chapters

| | Chapter | You will be able to explain |
|---|---|---|
| 1 | [What encryption promises](01-what-encryption-promises/) | Why hiding a message isn't enough |
| 2 | [Old ciphers, and how they broke](02-old-ciphers/) | What makes a cipher strong |
| 3 | [AES-GCM](03-aes-gcm/) | Modes, nonces, and tying a box to its place |
| 4 | [Hashes, HMAC and HKDF](04-hashes/) | Fingerprints, and one key into many |
| 5 | [Passwords](05-passwords/) | Salts, Argon2id, and why slow is good |
| 6 | [Public keys](06-public-keys/) | How strangers agree on a secret in public |
| 7 | [Signatures and TLS](07-signatures-and-tls/) | What happens when you open a website |
| 8 | [Quantum computers](08-quantum-computers/) | What Shor breaks, and what Grover only dents |
| 9 | [Harvest now, decrypt later](09-harvest-now-decrypt-later/) | Why this matters before the machine exists |
| 10 | [ML-KEM](10-ml-kem/) | How noise hides a secret |
| 11 | [X-Wing](11-x-wing/) | Why old and new are used together |
| 12 | [Changing the locks on a real product](12-envelopes-and-migration/) | How a live system moves, and what can go wrong |

They build on each other, so go in order.

## How to make it stick

1. Read a chapter, and run its program.
2. Do the exercise **before** you open the answer. Being stuck for a while is where the learning happens.
3. Close everything, and say the 30-second version out loud, in your own words.
4. The next day, answer the interview questions again without looking.

One chapter a day takes two weeks, with time to repeat.

## Words

| Word | Meaning |
|---|---|
| AEAD | Encryption that also detects changes, such as AES-GCM |
| Ciphertext | The scrambled message |
| Context, or additional data | Text that ties a box to its place |
| Data key, or DEK | The key that encrypts the data |
| Ephemeral key | Made for one use, then thrown away |
| Hybrid | Two algorithms together, safe if either holds |
| KDF | Makes keys from a secret: HKDF for strong secrets, Argon2id for passwords |
| KEK | A key whose only job is to lock other keys |
| KEM | A way to send a random secret to a public key |
| Nonce | A number used once |
| Tag | The part of a box that proves that nothing changed |

## A warning about the code

The programs here show ideas, and some show mistakes on purpose. Don't copy them into a product. Use the library.
