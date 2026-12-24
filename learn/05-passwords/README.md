# 5. Passwords

A random key has 256 bits of surprise. A password that a person can remember has perhaps 20 to 40. So the attacker
doesn't attack AES. They guess passwords.

## How databases get cracked

A site stores `SHA-256(password)` and the table leaks. A graphics card tries billions of SHA-256 guesses each second.
Common passwords fall in moments. SHA-256 isn't broken. It's *fast*, and here fast is the problem.

Three ideas fix this.

## 1. Salt

A **salt** is random bytes, different for each person, stored beside the hash. It isn't secret. Without it, an attacker makes one
big table of guesses and checks everyone at once, and two people with the same password have the same hash. With a salt, each
person must be attacked separately.

## 2. Slow

Use a function that is slow on purpose. A tenth of a second doesn't bother a person who signs in. It ruins an attacker
who needs a billion guesses.

## 3. Memory

Attackers have special chips that do simple work massively in parallel. So make each guess need a lot of **memory**, which is
expensive to copy a thousand times on a chip.

**Argon2id** does all three. It won a public contest in 2015, and is the usual recommendation today. This library uses 64 MiB and three
passes. `scrypt` also uses memory. `bcrypt` is older and uses little, but is still acceptable. PBKDF2 is only slow.

## Two jobs, often confused

- **Check a password.** Store the salt and the result. Compare when someone signs in.
- **Make a key from a password.** Never store the result. Use it to encrypt.

They can live together. An app can derive one master value from the password on your device, then use HKDF to make two
unrelated keys. These are the labels Envi uses:

```
master   = Argon2id(password, salt)
auth key = HKDF(master, "envi/auth/v1")    proves to the server who you are
KEK      = HKDF(master, "envi/kek/v1")     unlocks your private key
```

A server that sees only the first learns nothing about the second, because of HKDF. "KEK" means key-encryption key: a key
whose only job is to lock other keys. Chapter 12 shows why that is so useful.

## Details that bite

- **"é" can be written two ways** in Unicode, and different keyboards pick different ones. Same password, different bytes,
  locked out. Normalise first. This library does.
- **Check the settings a server sends you.** A dishonest server could ask for almost no work, and then guess easily. This
  library refuses anything below its default.
- **A slow function doesn't save a bad password.** `password1` still falls.

## Run it

```bash
go run ./05-passwords
```

It times both kinds of guess on your own computer.

## Your turn

Crack a four-digit PIN, then write the store and check that should have been used.

```bash
go test ./05-passwords/exercise
```

## Interview questions

<details><summary>How would you store passwords?</summary>

Argon2id with a random 16-byte salt for each person, and settings tuned to take a noticeable fraction of a second. Store the
salt and settings beside the hash, so they can be raised later when each person signs in. Compare in constant time, and limit
attempts.
</details>

<details><summary>What does a salt protect against, and what doesn't it?</summary>

It stops tables made in advance, and stops one guess from checking everybody. It does nothing to slow down
guesses against one chosen person. That is Argon2id's job.
</details>

<details><summary>Why does memory matter?</summary>

Attackers use graphics cards and custom chips with thousands of small cores. They have a lot of computing power, but memory
for each core is limited. Needing 64 MiB for each guess cuts how many they can run at once.
</details>

<details><summary>Do quantum computers make passwords easier to crack?</summary>

In theory, search gets faster. In practice each guess would run Argon2id, with its 64 MiB, inside a quantum computer. Weak
passwords fall to ordinary computers long before that matters.
</details>

## In 30 seconds

> Passwords are guessable, so the defence is to make each guess expensive. A salt makes the attacker work on one person at a
> time. Argon2id makes each guess slow and memory-hungry, which hurts graphics cards most. If I also need an encryption key from the
> password, I derive two separate keys with HKDF, so the server can check one and never learn the other.

Next: [6. Public keys](../06-public-keys/)
