# 2. Old ciphers, and how they broke

Old ciphers are toys now, but each one broke for a reason that still breaks real systems. Learn the reasons.

## Caesar: too few keys

Move each letter along by a fixed number. With 3, `A` becomes `D`.

There are only 25 useful keys, so try them all. This is **brute force**.

**Lesson: there must be too many keys to try.** Modern keys have 256 bits. That's 2^256 keys, a number with 78 digits.

## Substitution: patterns survive

Swap each letter for another, in any order. Now there are 26! orders, about 2^88. Too many to try, and it still falls.

In English, `E` is the most common letter. The most common letter in the ciphertext is probably `E`. This is **frequency
analysis**, described by Al-Kindi in the ninth century.

**Lesson: many keys aren't enough. Ciphertext must look random, with no trace of the message.**

## Enigma: people and habits

Rotors changed the substitution at each letter. The machine had one flaw that helped: a letter never became itself. The
operators helped more, with predictable messages such as weather reports.

**Lesson: attackers know, or guess, part of your message.** A good cipher stays safe even when they choose the message.

## One-time pad: perfect, and nearly useless

XOR the message with a random key that is as long as the message, used once. Claude Shannon proved in the 1940s that this
is unbreakable. Every message of that length is equally likely.

But the key is as long as everything you will ever say, and you have to deliver it safely first. And use it twice, and it
breaks at once:

```
c1 = m1 XOR key
c2 = m2 XOR key
c1 XOR c2 = m1 XOR m2      the key is gone
```

Know or guess one message, and you have the other.

**Lesson: never use the same key stream twice.** Remember this in the next chapter. It's the most common way that people
break AES-GCM.

## Run it

```bash
go run ./02-old-ciphers
```

## Your turn

Two small attacks: break Caesar without being told the key, and read a message from a pad that was used twice.

```bash
go test ./02-old-ciphers/exercise
```

## Interview questions

<details><summary>If the one-time pad is perfect, why don't we use it?</summary>

The key must be random, as long as all the data, never used again, and delivered safely first. If you can deliver that
much key safely, you could deliver the message the same way. AES needs only 32 bytes for a huge amount of data.
</details>

<details><summary>What does "computationally secure" mean?</summary>

It can be broken in theory by trying every key, but not with any realistic amount of time and energy. AES is
computationally secure. The one-time pad is secure even against unlimited computing power.
</details>

<details><summary>What is a known-plaintext attack?</summary>

The attacker has a message and its ciphertext, and uses them to learn the key or read other messages. A stronger version
is chosen-plaintext: they pick the message. Modern ciphers must survive both.
</details>

## In 30 seconds

> Caesar fell because it has 25 keys. Substitution has plenty of keys, but keeps the patterns of the language. The
> one-time pad is provably perfect, until you use it twice. So a modern cipher needs a huge number of keys, output that
> looks random, and a rule against ever reusing its key stream.

Next: [3. AES-GCM](../03-aes-gcm/)
