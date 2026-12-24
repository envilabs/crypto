# 10. ML-KEM: hiding a secret in noise

We need a new problem that's easy forwards and hard backwards, for quantum computers too. The winner is surprisingly
simple: school algebra with small mistakes in it.

## A puzzle you can solve

Find the secret numbers `s1` and `s2`, with every result taken mod 97:

```
14 s1 + 15 s2 = 62
13 s1 + 41 s2 = 9
```

Two unknowns, two equations. A computer solves thousands of these instantly.

## The same puzzle with noise

Now add a small error, -1, 0 or 1, to each result, and don't say which:

```
14 s1 + 15 s2 = 62, roughly
13 s1 + 41 s2 = 9,  roughly
```

The usual method multiplies and adds equations together, and each step makes the errors bigger. After a few steps they drown the
answer. With hundreds of unknowns, no known method works, on any computer.

This is **Learning With Errors**, or LWE, described by Oded Regev in 2005. In pictures, it's about finding the nearest point of a
**lattice**, a regular grid, but in hundreds of dimensions. In two you can see the answer. In hundreds, directions stop
being something you can check one by one.

## Locking one bit

- **Private key:** the numbers `s`.
- **Public key:** many rows of `a`, and `b = a·s + small error`.

To send a bit, add up a random handful of the public rows. You get a new row `u`, and a total `v`. To send **0**, leave `v` as
it is. To send **1**, add 48 to it, half of 97.

The receiver knows `s`, so they compute `v - u·s`. The secret part cancels, and what's left is a few small errors, plus 48 or not:

```
near 0   ->  the bit is 0
near 48  ->  the bit is 1
```

Small noise doesn't disturb the receiver. Without `s`, `v` looks random.

## From toy to ML-KEM

**ML-KEM** is the real version, a NIST standard since August 2024 ([FIPS 203](https://csrc.nist.gov/pubs/fips/203/final)). You may know
it by its earlier name, **Kyber**. Differences:

- The numbers are mod 3329, and grouped in polynomials of 256. That makes keys smaller and the maths faster. The "ML" stands
  for *module lattice*, the name for this grouping.
- It locks 256 bits, not one.
- It's built so that sending damaged messages and watching the reaction teaches an attacker nothing.

| | Public key | Ciphertext | Meant to match |
|---|---:|---:|---|
| ML-KEM-512 | 800 | 768 | AES-128 |
| **ML-KEM-768** | 1,184 | 1,088 | AES-192 |
| ML-KEM-1024 | 1,568 | 1,568 | AES-256 |
| X25519, to compare | 32 | 32 | Broken by Shor |

It's fast, often as fast as X25519. The price is size: about 35 times bigger.

## A KEM isn't Diffie-Hellman

**KEM** means key encapsulation mechanism. The shape is different:

```
Diffie-Hellman:  both sides send a public key, and both compute the secret
KEM:             (ciphertext, secret) = encapsulate(public key)
                 secret               = decapsulate(private key, ciphertext)
```

You can't choose the secret. It comes out random, and you use it with HKDF and AES. For sealed boxes and TLS this fits well.
For designs that need both sides' long-term keys combined, it's a real redesign.

## A trap: it doesn't complain

Give ML-KEM a damaged ciphertext, and there's no error. It returns a *different, random-looking secret*. That's on purpose, so that
an attacker learns nothing. Your AES-GCM tag is what notices. Never use the secret without an authenticated step after it.

## Run it

```bash
go run ./10-ml-kem
```

## Your turn

Write both sides of the one-bit version.

```bash
go test ./10-ml-kem/exercise
```

## Interview questions

<details><summary>What hard problem is ML-KEM based on?</summary>

Module Learning With Errors: solve a large system of linear equations when each result has a small random error. Without the errors, it's
school algebra. With them, in hundreds of dimensions, no efficient method is known, ordinary or quantum.
</details>

<details><summary>Why doesn't Shor's algorithm break it?</summary>

Shor needs a hidden period to find. The noise means that there's no clean repeating structure to measure. That isn't a proof that no
quantum attack exists. It's many years of people trying without success.
</details>

<details><summary>What is the difference between a KEM and Diffie-Hellman?</summary>

In Diffie-Hellman, both parties contribute a public key, and those can be made ahead of time and reused. In a KEM, one side uses the
other's public key to produce a random secret and a ciphertext that carries it. It's one-way, so it isn't always a drop-in replacement.
</details>

<details><summary>What did you have to change because of the sizes?</summary>

Anything that assumed 32 bytes: length checks, database columns, request limits, headers, QR codes. A public key goes from 32 to over a
thousand bytes.
</details>

<details><summary>Kyber or ML-KEM?</summary>

The same design. Kyber was the entry in the contest, and ML-KEM is the final standard, with small changes. They don't work together, so
check which one a library really has.
</details>

## In 30 seconds

> ML-KEM hides a secret in linear equations with small errors. Without the errors it's easy algebra. With them, in hundreds of
> dimensions, nobody knows an efficient attack, even with a quantum computer. It's fast. The cost is size, about a kilobyte instead of 32
> bytes, and it's a KEM, so the protocol changes shape a little.

Next: [11. X-Wing](../11-x-wing/)
