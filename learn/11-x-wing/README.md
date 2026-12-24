# 11. X-Wing: why we use old and new together

ML-KEM resists quantum computers, as far as anyone knows. Should you drop X25519 and move on? Almost everyone says: not yet.

## A story about being too sure

**SIKE** was a post-quantum candidate with small keys and elegant maths. It got as far as the fourth round of NIST's contest. In 2022,
two researchers [broke its smallest version](https://eprint.iacr.org/2022/975) in about ten minutes, on one core of an *ordinary* computer.
Nobody had seen it coming.

ML-KEM rests on different and older maths, and has been studied far more. But it's young beside X25519, and so is the code that
implements it.

## Hybrid: make the attacker win twice

Use both, and mix the two secrets into one:

| | X25519 breaks | ML-KEM breaks | Both break |
|---|---|---|---|
| X25519 alone | **Lost** | Safe | Lost |
| ML-KEM alone | Safe | **Lost** | Lost |
| Hybrid | Safe | Safe | Lost |

If a quantum computer arrives, ML-KEM protects you. If someone finds a flaw in ML-KEM, X25519 still protects you against everyone
without a quantum computer. The cost is 32 extra bytes and a little time.

## Mixing is easy to get wrong

Some tempting ideas:

- **XOR the two secrets.** An attacker who controls one can steer the result.
- **Encrypt with one, then the other.** It can work, but the details are full of traps.
- **Hash the two secrets together.** Close, but it can miss something: is the result tied to *this* exchange and *this* recipient?

So use a design that people have analysed. **X-Wing** is one:

```
shared = SHA3-256( ML-KEM secret
                 | X25519 secret
                 | X25519 ephemeral public key
                 | X25519 recipient public key
                 | \.//^\ )
```

The last part is a six-byte label, so that this hash can't be confused with any other. It's drawn to look like an X-Wing fighter.

Why are the X25519 public keys in there, but no ML-KEM ones? ML-KEM already ties its secret to its own key and ciphertext. X25519
doesn't. X-Wing's authors proved that this is enough, which keeps it small and fast. That is why a combination made for these two
algorithms can't simply be reused for another pair.

One more nice property: the whole private key is **32 random bytes**. Both real keys are grown from it.

## What this library does with it

```
1.  X-Wing with the recipient's public key    ->  ciphertext and shared secret
2.  HKDF, with the ciphertext and public key  ->  box key
3.  AES-256-GCM, with your context            ->  box
```

Every line is a chapter you have read. The code is about 40 lines: [go/seal.go](../../go/seal.go), with X-Wing itself in
[go/xwing.go](../../go/xwing.go). Then look at the same thing in [TypeScript](../../ts/src/seal.ts) and [Rust](../../rust/src/seal.rs).

You see the same idea in TLS as `X25519MLKEM768`, which mixes the two in its own way.

X-Wing is an [Internet-Draft](https://datatracker.ietf.org/doc/draft-connolly-cfrg-xwing-kem/), not a finished standard. ML-KEM and X25519
both are.

## Run it

```bash
go run ./11-x-wing
```

## Your turn

Write the mixing step. The test uses the vectors published with the draft, the same ones that this library must pass.

```bash
go test ./11-x-wing/exercise
```

## Interview questions

<details><summary>Why a hybrid? Isn't ML-KEM enough?</summary>

ML-KEM is standardised and well studied, but young. A hybrid is safe as long as either part is. SIKE is the warning: a
candidate from a late round, broken on an ordinary computer. The extra cost is tiny, so it's cheap insurance.
</details>

<details><summary>How do you combine two shared secrets safely?</summary>

Put both into a hash or KDF, together with what ties them to this exchange, and a label. Better: use a construction with a published proof,
such as X-Wing, and don't invent one.
</details>

<details><summary>Why X-Wing and not ML-KEM-1024 on its own?</summary>

They answer different worries. A bigger ML-KEM helps against slightly better attacks on lattices. It doesn't help if the design or
the code has a real flaw. A second, unrelated algorithm does. Some rules, such as the NSA's CNSA 2.0, ask for ML-KEM-1024, and then you follow the rules.
</details>

<details><summary>How do you know that your implementation is right?</summary>

Published test vectors: fixed inputs with known outputs. Then a second implementation in another language that opens the first one's boxes. Then
negative tests: flip each byte, cut it short, use the wrong key, and expect a refusal every time.
</details>

## In 30 seconds

> New cryptography can fail in surprising ways, and SIKE did. So we run X25519 and ML-KEM together and hash both secrets into one. An
> attacker has to break both. The mixing has traps, so I use X-Wing, a published design with a proof, and check it against its test
> vectors.

Next: [12. Changing the locks on a real product](../12-envelopes-and-migration/)
