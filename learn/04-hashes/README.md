# 4. Hashes, HMAC and HKDF

Encryption gets the attention. These three do most of the quiet work.

## Hash: a fingerprint

A hash takes any amount of data and gives a fixed size: 32 bytes for **SHA-256**. No key. A good one has three properties:

1. From the fingerprint, you can't find the data.
2. Given some data, you can't find other data with the same fingerprint.
3. You can't find *any* two pieces of data that match. This is a **collision**.

Change one letter, and about half the bits change.

MD5 and SHA-1 are broken for the third property. People have made two different files with the same fingerprint.
SHA-256, SHA-512 and SHA-3 are fine.

A hash proves nothing about who made it. If I send you a file and its hash, an attacker can swap both.

## HMAC: a fingerprint with a key

**HMAC** mixes a secret key into the hash. Only someone with the key can make the right value, so it proves that a message
is unchanged and came from a key holder. It's behind signed cookies, webhooks, and the six-digit codes in an authenticator
app.

Why not just `SHA-256(key || message)`? With SHA-256 that has a hole. Someone who sees the result can add text to the end
and work out the new value, without the key. This is a **length extension** attack. HMAC hashes twice to prevent it.

**Compare in constant time.** A normal comparison stops at the first wrong byte, so it answers a tiny bit faster for a worse
guess. Repeat many times and the timing leaks the value. Use `hmac.Equal`.

## HKDF: one key into many

You have one good key and need several: one for files, one for messages. Don't use the same key for both, because mixing uses
can create attacks, and one leak loses everything.

**HKDF** makes many keys from one. It has two steps, and both are just HMAC:

```
extract:  prk = HMAC(salt, secret)            squeeze the secret into 32 good bytes
expand:   key = HMAC(prk, purpose || 0x01)    make a key for this purpose
```

The purpose is a label such as `myapp/files/v1`. Different label, unrelated key. Knowing one of them doesn't help with the
others, or with the secret. Put a version in the label: it costs nothing now, and saves you later.

HKDF does **not** make a weak secret strong. A password put through HKDF is as easy to guess as before. That's the next
chapter.

## Run it

```bash
go run ./04-hashes
```

## Your turn

Write HKDF yourself from HMAC, in about five lines, and a safe check for a signed message.

```bash
go test ./04-hashes/exercise
```

Then compare with [go/derive.go](../../go/derive.go).

## Interview questions

<details><summary>Hash or HMAC: when do you use which?</summary>

A hash when nobody is trying to fool you, or when the hash itself comes from a trusted place, such as a checksum on a
signed page. HMAC when you need to know that a key holder made it. Webhooks are the usual example.
</details>

<details><summary>What is key separation?</summary>

One key for one job. Derive a key per purpose with HKDF, so a weakness or leak in one place doesn't reach the others.
</details>

<details><summary>Why compare in constant time?</summary>

An ordinary comparison returns at the first difference. The time it takes tells an attacker how many bytes were right, so
they can guess one byte at a time instead of all of them at once.
</details>

<details><summary>Do quantum computers break SHA-256?</summary>

No. They speed up search, but 256 bits leave plenty of room. NIST doesn't plan to replace it.
</details>

## In 30 seconds

> A hash is a fingerprint anyone can make. An HMAC is a fingerprint only a key holder can make. HKDF uses HMAC to turn one
> good key into a separate key for each purpose. I label each one with a purpose and a version, and compare tags in
> constant time.

Next: [5. Passwords](../05-passwords/)
