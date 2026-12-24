# 7. Signatures and TLS

Chapter 6 left a hole. You can agree on a secret with someone, but who are they?

## Signatures

A signature uses a key pair the other way round. The **private** key signs, and anyone with the **public** key can check.

| | HMAC | Signature |
|---|---|---|
| Who can make it | Anyone with the shared key | Only the private key holder |
| Who can check it | Anyone with the shared key | Everyone |
| Proves it to a third person | No, either side could have made it | Yes |

Common ones: RSA, **ECDSA** and **Ed25519**. You meet them in app updates, sign-in tokens (JWT), passkeys, Git commits and
certificates.

A signature isn't "encrypting with the private key". People say it, and it's wrong: signing hides nothing.

## The attacker in the middle

Diffie-Hellman without identity:

```
Ada <---- secret 1 ----> Attacker <---- secret 2 ----> Ben
```

Both think that they're talking to each other. The fix is to **sign the public keys you exchange**. The attacker can't sign as
Ben, so their key is refused.

But how does Ada know Ben's signing key? Someone she already trusts signs a statement: "this key belongs to ben.com". That
statement is a **certificate**, and the someone is a **certificate authority**. Your device comes with a list of those it
trusts.

## What happens when you open a website

This is TLS 1.3, and it's everything so far, in order:

1. **Hello.** Your browser sends a fresh public key.
2. **Reply.** The server sends its own fresh public key. Both sides now have a shared secret (chapter 6).
3. **Keys.** HKDF turns the secret into separate keys for each direction (chapter 4).
4. **Who.** The server sends its certificate, and signs the whole conversation so far. The attacker in the middle fails here.
5. **Finished.** Both sides send an HMAC of the conversation, which proves that nobody changed it.
6. **Data.** AES-GCM or ChaCha20-Poly1305 (chapter 3).

Fresh keys in steps 1 and 2 give forward secrecy.

TLS uses two kinds of public-key cryptography, with two different jobs: **key exchange** protects what you say, and
**signatures** prove who you're talking to. A quantum computer breaks both, but not with the same urgency. That's chapter 9.

## Run it

```bash
go run ./07-signatures-and-tls                  # offline
go run ./07-signatures-and-tls cloudflare.com   # also connects, and shows what was agreed
```

The second line may show `X25519MLKEM768`. That's post-quantum key exchange, already in daily use.

## Your turn

Stop the attacker in the middle: sign the key exchange, and check it.

```bash
go test ./07-signatures-and-tls/exercise
```

## Interview questions

<details><summary>What happens when you type https://example.com?</summary>

After the DNS lookup and TCP connection: TLS. Both sides exchange fresh public keys and derive a shared secret. The server proves its
identity with a certificate and a signature over the conversation. HKDF makes the session keys. Both confirm that nothing was
changed. Then HTTP runs inside authenticated encryption.
</details>

<details><summary>What does a certificate prove?</summary>

That a certificate authority checked that whoever holds this key controls this domain name. It doesn't prove that the site is
honest.
</details>

<details><summary>Signature or HMAC for an API?</summary>

HMAC when both sides are yours or already share a secret. It's simpler and faster. A signature when many people check, or when those
who check mustn't be able to create, such as with sign-in tokens used by many services.
</details>

<details><summary>How can a man-in-the-middle attack still happen with TLS?</summary>

If the client trusts a bad authority, skips certificate checks, or accepts plain HTTP first. Turning off verification "to
make it work" is the usual cause.
</details>

## In 30 seconds

> Key exchange gives you a secret with someone. Signatures tell you who. TLS 1.3 does both: fresh keys for the secret, a
> certificate and signature for identity, HKDF for session keys, and AES-GCM for the data. The two halves fail differently
> against a quantum computer, so they get replaced on different schedules.

Next: [8. Quantum computers](../08-quantum-computers/)
