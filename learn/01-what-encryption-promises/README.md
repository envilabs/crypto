# 1. What encryption promises

People say "it's encrypted" as if that were one thing. It's three promises, and you can have one without the others.

| Promise | Question it answers | Broken when |
|---|---|---|
| **Secrecy** | Can someone else read it? | A thief reads your message |
| **Integrity** | Has someone changed it? | A thief changes 100 to 900 |
| **Authenticity** | Did it really come from them? | A thief sends a message in your name |

## The words

- **Plaintext**: the message. **Ciphertext**: the scrambled message.
- **Key**: the secret that turns one into the other. Usually 32 random bytes.
- **Algorithm** or **cipher**: the public recipe that uses the key.

The recipe is public on purpose. This is **Kerckhoffs's principle**, from 1883: a system should stay safe when everything
about it is known, except the key. A key is easy to replace. A secret recipe isn't, and nobody outside can check it.

## Two families

- **Symmetric**: one key locks and unlocks. Fast. The hard part is getting the key to the other person.
- **Public key**: one key locks, a different one unlocks. Slow, but it solves the hard part.

Almost every real system uses both: public keys to agree on a symmetric key, then the symmetric key for the data. That is
called **hybrid encryption**. Keep this picture in mind, because quantum computers break one family and not the other.

## Secrecy alone isn't enough

Here is the surprise of this chapter. Some ciphers mix the message with a stream of random-looking bytes:

```
ciphertext = message XOR stream
```

An attacker can't read it. But if they flip one bit of the ciphertext, the same bit flips in the message. When they
know what the message looks like, they can change it to what they want, **without the key and without reading it**.

Modern ciphers add a **tag**, a short check that only the key holder can make. Change anything and the tag stops matching.
Encryption with a tag is called **authenticated encryption**. It's the only kind you should use.

## Run it

```bash
go run ./01-what-encryption-promises
```

It locks a payment, changes the amount without the key, and shows the bank accepting it. Then it tries the same with
authenticated encryption.

## Your turn

Open `exercise/exercise.go`. You get a locked payment and no key. Change the amount.

```bash
go test ./01-what-encryption-promises/exercise
```

## Interview questions

<details><summary>What is the difference between encryption and authentication?</summary>

Encryption hides content. Authentication proves it's unchanged and came from someone with the key. A cipher can do
the first without the second, and then an attacker can change messages they can't read. That is why we use
authenticated encryption, such as AES-GCM.
</details>

<details><summary>Why publish the algorithm? Isn't secret better?</summary>

Kerckhoffs's principle: assume the attacker knows everything but the key. Published algorithms get attacked by experts for
years before we trust them. A secret algorithm has had no such test, and it can't be replaced quickly when it leaks.
</details>

<details><summary>Encoding, hashing, encryption: what's the difference?</summary>

Encoding, such as Base64, changes how data is written. No key, anyone reverses it. Hashing makes a fixed-size
fingerprint that can't be reversed. Encryption is reversible, but only with the key.
</details>

## In 30 seconds

> Encryption promises secrecy, integrity and authenticity, and they're separate. An old-style cipher can hide a payment and
> still let someone change the amount blind. So real systems use authenticated encryption, where any change is detected.
> And the algorithm is always public. Only the key is secret.

Next: [2. Old ciphers, and how they broke](../02-old-ciphers/)
