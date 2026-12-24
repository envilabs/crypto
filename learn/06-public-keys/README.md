# 6. Public keys

Until 1976, two people had to meet, or trust a courier, before they could talk in secret. Then came an idea that sounds
impossible: agree on a secret in public, while the attacker hears every word.

## One-way maths

It rests on calculations that are easy forwards and hard backwards:

- Multiply two large primes: instant. Find the primes from the result: hopeless when it has 600 digits.
- Raise a number to a power and keep the remainder: instant. Find the power from the remainder: hopeless.

The second is the **discrete logarithm** problem.

## Diffie-Hellman, with small numbers

Everyone knows a prime `p = 23` and a base `g = 5`.

| | Ada | Ben |
|---|---|---|
| Picks a secret | 6 | 15 |
| Sends in public | 5^6 mod 23 = **8** | 5^15 mod 23 = **19** |
| Combines | 19^6 mod 23 = **2** | 8^15 mod 23 = **2** |

Both got 2. Both computed 5^(6 x 15), in a different order. The attacker saw 23, 5, 8 and 19, and needs one of the secret
powers. With 23 they can try them all. With a number of 600 digits, they can't.

## Elliptic curves

The same trick works with points on a curve instead of powers. The backwards problem is harder for its size, so the numbers can be
much smaller: 32 bytes instead of 256 or more. **X25519** is Diffie-Hellman on a curve called Curve25519. It's fast, and
designed so that it's hard to use wrongly. It's in WhatsApp, Signal, SSH and most web traffic.

## RSA

**RSA**, from 1977, uses the other problem. Your public key contains `n = p x q`. Anyone can lock a small message with it. Unlocking
needs `p` and `q`. It's still common in certificates. For new designs, curves are smaller and have fewer traps.

## You never encrypt data with these

They're slow, and handle only a few bytes. So:

1. Make a fresh key pair for this one message. It's called **ephemeral**.
2. Do Diffie-Hellman between it and the recipient's public key.
3. Put the shared secret through HKDF to get an AES key.
4. Encrypt the data with AES-GCM. Send the ephemeral public key along.

This is a **sealed box**. Only the recipient's private key can redo step 2.

## Two problems remain

**Who am I talking to?** The attacker can sit in the middle and do one exchange with each side. Diffie-Hellman gives
secrecy with *someone*. Chapter 7 fixes that.

**What if the backwards problem becomes easy?** Then every message ever recorded opens. Chapter 8.

## Forward secrecy

If both sides use fresh keys for each conversation and then delete them, stealing a long-term key later doesn't open old
conversations. TLS 1.3 always does this. A sealed box in a database can't: it must open next year, so the recipient's key
has to live that long.

## Run it

```bash
go run ./06-public-keys
```

## Your turn

Write the small version of Diffie-Hellman, then break it.

```bash
go test ./06-public-keys/exercise
```

## Interview questions

<details><summary>Explain Diffie-Hellman simply.</summary>

Each side picks a secret number and publishes a value made from it. Each combines their own secret with the other's public
value, and both get the same result. An eavesdropper has both public values, but would have to run the maths
backwards to get a secret, and that's infeasible for well-chosen sizes.
</details>

<details><summary>Why not encrypt everything with RSA?</summary>

It's slow, limited to messages smaller than the key, and unsafe without careful padding. Use a public key to set up a symmetric
key, then encrypt the data with that.
</details>

<details><summary>What is forward secrecy?</summary>

Past sessions stay secret even if a long-term key is stolen later. It comes from ephemeral keys that are deleted after use.
</details>

<details><summary>Why are elliptic curve keys so much smaller than RSA keys?</summary>

The best known ordinary attack on RSA is faster than brute force, so RSA needs large numbers to make up for it. No such shortcut is
known for good curves. A 256-bit curve matches RSA with 3072 bits. Against a quantum computer, both fall.
</details>

## In 30 seconds

> Public-key cryptography lets strangers agree on a secret in the open. It relies on maths that's easy forwards and
> infeasible backwards. In practice it only sets up a symmetric key, and AES does the heavy work. X25519 is the modern choice.
> Its weakness is that the "infeasible" part assumes an ordinary computer.

Next: [7. Signatures and TLS](../07-signatures-and-tls/)
