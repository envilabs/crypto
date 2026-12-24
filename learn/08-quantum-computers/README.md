# 8. Quantum computers

## What they are, in one paragraph

An ordinary bit is 0 or 1. A **qubit** can be in a mix of both, and many qubits together can be in a mix of a huge number of states. That
is *not* "trying every answer at once", because when you look you get only one of them, at random. The skill is to arrange the
computation so that wrong answers cancel out, like waves, and right ones add up. We know how to do that for only a few
problems. Two of them matter here.

## Shor's algorithm breaks public keys

Take a number and raise it to higher and higher powers, keeping the remainder:

```
2^1, 2^2, 2^3 ... mod 15  =  2, 4, 8, 1, 2, 4, 8, 1 ...
```

It repeats. The length of the loop is the **period**, here 4. In 1994, Peter Shor showed two things:

1. A quantum computer can find the period of such a loop quickly, because finding rhythms is exactly what waves are good at.
2. If you know the period, ordinary arithmetic gives you the factors.

For 15: the period is 4, so take 2^(4/2) = 4. Then gcd(4-1, 15) = **3** and gcd(4+1, 15) = **5**. Done.

That breaks **RSA**. A small change to the same idea solves the discrete logarithm, which breaks **Diffie-Hellman and every
elliptic curve**. A longer key doesn't help: the attacker's work grows only slowly with it.

## Grover's algorithm only dents the rest

Grover, from 1996, speeds up searching: instead of N tries, about the square root of N.

| | Ordinary search | With Grover |
|---|---:|---:|
| AES-128 | 2^128 | 2^64 |
| AES-256 | 2^256 | 2^128 |

2^64 sounds breakable. But those steps have to run one after the other, each is a full AES inside a quantum computer, and
splitting the work over many machines gains little. Most experts consider AES-128 fine, and AES-256 more than fine. The
same goes for SHA-256.

## So what's broken?

| Broken by Shor | Not broken |
|---|---|
| RSA | AES, ChaCha20 |
| Diffie-Hellman | SHA-2, SHA-3 |
| X25519, P-256, all curves | HMAC, HKDF |
| ECDSA, Ed25519 | Argon2id |

Remember the two families from chapter 1. Public key: broken. Symmetric: fine.

## When?

Nobody knows. Today's machines are far too small, and they make too many errors. One dependable *logical* qubit needs many noisy
*physical* ones. But the estimates of what's needed keep falling:

| Year | Estimate | To break |
|---|---|---|
| 2019 | [20 million physical qubits, 8 hours](https://arxiv.org/abs/1905.09749) | RSA-2048 |
| 2025 | [Under 1 million, less than a week](https://arxiv.org/abs/2505.15917) | RSA-2048 |
| March 2026 | [Under 500,000, in minutes](https://arxiv.org/abs/2603.28846) | A 256-bit elliptic curve |
| October 2026 | [22,593 of a different kind, about 3 days](https://thequantuminsider.com/2026/10/29/alice-bob-22593-qubits-break-rsa-2048/) | RSA-2048 |

These are calculations, not attacks. They make different assumptions about hardware that hasn't been built, so don't compare the
numbers directly. The last is from a company about its own design. The direction is the point. Checked in December 2026.

Two things people often get wrong:

- **Elliptic curves aren't safer than RSA here.** Their keys are smaller, so they may well fall first.
- **"Post-quantum" cryptography runs on ordinary computers.** It's ordinary maths that a quantum computer isn't known to break.
  "Quantum cryptography" is something else, and needs special hardware.

## Run it

```bash
go run ./08-quantum-computers
```

It does Shor's arithmetic, with an ordinary slow search in place of the quantum step.

## Your turn

You're given the period. Turn it into factors.

```bash
go test ./08-quantum-computers/exercise
```

## Interview questions

<details><summary>Which cryptography do quantum computers break, and why?</summary>

Public-key cryptography that rests on factoring or discrete logarithms: RSA, Diffie-Hellman, elliptic curves. Shor's
algorithm finds hidden periods efficiently, and both problems can be turned into finding a period. Symmetric ciphers and hashes
have no such structure, so only Grover's search applies, and larger keys are enough.
</details>

<details><summary>Why not just use longer RSA keys?</summary>

Longer keys work when attacks get much harder with size. Shor's work grows slowly with key length, so keys would have to become
absurdly big. You need different maths.
</details>

<details><summary>Is AES-128 broken by Grover?</summary>

Not in practice. It would take around 2^64 steps in sequence, each a full AES computed on error-corrected qubits, and it doesn't split
well over many machines. AES-256 is a cheap extra margin.
</details>

<details><summary>When will a quantum computer break RSA?</summary>

Honest answer: nobody knows, and be wary of anyone who gives a date. What we can say is that estimates of the hardware needed fell
from 20 million qubits in 2019 to under a million in 2025, and further in 2026 under other assumptions. Migration takes
years, so you plan with that uncertainty.
</details>

## In 30 seconds

> Shor's algorithm finds the period in a repeating pattern, and that's enough to break RSA, Diffie-Hellman and elliptic curves. Longer
> keys don't save them. Grover only gives a square-root speed-up against AES and hashes, so 256 bits is plenty. No machine can do it
> today, but the estimated size needed keeps shrinking.

Next: [9. Harvest now, decrypt later](../09-harvest-now-decrypt-later/)
