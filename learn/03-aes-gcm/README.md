# 3. AES-GCM: one shared key

This is the workhorse. Your disk, your messages and most websites use it, or its close cousin ChaCha20-Poly1305.

## AES

AES came out of a public contest and became a US standard in 2001. It takes a block of 16 bytes and a key, and gives 16
bytes that look random. Same key and same block, same result.

Inside, it repeats a few simple steps 14 times for a 256-bit key: swap bytes using a table, move them around, mix them, and
XOR in part of the key. You don't need the details to use it well. You need to know what it's not: **AES alone encrypts
one 16-byte block, and nothing else.** A *mode* turns it into something that handles messages.

## Modes

**ECB**: encrypt each block separately. Equal blocks give equal ciphertext, so patterns show through. The famous example is
an encrypted picture of a penguin that still looks like a penguin. Never use it.

**CTR**: encrypt the numbers 1, 2, 3... and XOR the results with the message. It turns AES into a stream, like a one-time
pad made from a short key. It hides patterns but doesn't notice changes, as you saw in chapter 1.

**GCM**: CTR, plus a 16-byte tag over everything. Secrecy and integrity together. Use this.

## The nonce

A **nonce** is a number used once. AES-GCM takes a 12-byte nonce so that the same message encrypts differently each time.
It isn't secret, and is usually stored in front of the ciphertext.

**Never use a nonce twice with the same key.** The stream repeats, and you're back at the pad used twice. In GCM it's worse:
the attacker can also work out what they need to forge tags.

With random nonces, one key is safe for about 2^32 messages. After that, the chance of a repeat gets too high, by the same
maths as shared birthdays in a room.

## Associated data: the quiet hero

GCM can also protect text that isn't encrypted. It's called **additional data**. You must give the same text to unlock.

Why care? Say a database has Ada's salary and Bob's salary, both encrypted with the same key. Someone with access to the
database, but not to the key, copies Ada's box into Bob's row. It unlocks perfectly: right key, right tag, wrong place.

If each box is tied to `salary|ada`, it won't open in Bob's row. This library calls it the **context**, and makes you
give one.

## What's in a box

```
nonce (12 bytes) | ciphertext (as long as the message) | tag (16 bytes)
```

## Run it

```bash
go run ./03-aes-gcm
```

## Your turn

Write `Encrypt` and `Decrypt` yourself with Go's standard library. The test checks that your boxes open with the real
library, and the other way round. Then compare yours with [go/encrypt.go](../../go/encrypt.go),
[ts/src/encrypt.ts](../../ts/src/encrypt.ts) and [rust/src/encrypt.rs](../../rust/src/encrypt.rs).

```bash
go test ./03-aes-gcm/exercise
```

## Interview questions

<details><summary>What happens if you reuse a nonce in AES-GCM?</summary>

The same key and nonce give the same key stream. XOR two ciphertexts and the stream cancels, leaving the two messages XORed
together. The attacker can also recover the key used for tags, and forge messages. It's a total failure for
that nonce's messages and for integrity under that key.
</details>

<details><summary>Why is ECB bad if AES is strong?</summary>

AES is strong for one block. ECB uses it the same way for every block, so equal blocks look equal. The weakness is the mode,
not the cipher.
</details>

<details><summary>What is additional authenticated data for?</summary>

It ties a ciphertext to its place or purpose without encrypting that text. It stops someone from moving a valid box to
another row, user or version. Forgetting it is a common design mistake, because everything still seems to work.
</details>

<details><summary>AES-128 or AES-256?</summary>

Both are safe today. AES-256 leaves more room against quantum search, and against attacks on many keys at once. It costs
a little speed. This library always uses 256.
</details>

<details><summary>AES-GCM or ChaCha20-Poly1305?</summary>

Both are authenticated encryption and both are fine. AES-GCM is fastest on chips with AES instructions, which is most of
them. ChaCha20 is fast and constant-time in plain software. XChaCha20 takes a 24-byte nonce, so random ones never
realistically repeat.
</details>

## In 30 seconds

> AES scrambles one 16-byte block. A mode makes it useful, and GCM is the one to use, because it hides the message and
> detects changes. It has one sharp edge: never repeat a nonce with the same key. And I tie every box to its context, so a
> valid box can't be moved somewhere it doesn't belong.

Next: [4. Hashes, HMAC and HKDF](../04-hashes/)
