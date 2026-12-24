# 12. Changing the locks on a real product

Everything so far was one box at a time. Now: a team shares a hundred secrets, people join and leave, and one day the locks
themselves must change. This is how Envi Secrets is designed, and the best chapter to know well for an interview.

The design and the tests here are real. The change is being rolled out in steps, so this chapter describes the plan.

## Envelope encryption

Ada, Ben and Cy share a project with 100 secrets. Sealing each secret to each person makes 300 boxes, and adding
someone means 100 more. Instead:

```
data key  --encrypts-->  every secret          (AES-GCM, once each)
Ada's public key  --seals-->  the data key     (one small envelope each)
Ben's public key  --seals-->  the data key
Cy's public key   --seals-->  the data key
```

Three people, three envelopes. Adding someone is one more envelope. The secrets don't change.

There's one more layer. Ada's private key is itself encrypted, with a key made from her password (chapter 5). So:

```
password  ->  KEK  ->  private key  ->  data key  ->  secret
```

Each layer can change without touching those below it. A new password only means locking one private key again.

## Removing someone

Delete Cy's envelope. Done? **No.** Cy may have kept the data key. To really remove someone, make a **new data key** and encrypt every
secret again. And Cy still remembers the secrets they already read, so change the important ones where they're used, too.

## The post-quantum change

The envelopes used X25519, which Shor breaks. The secrets inside used AES-256, which is fine. So the obvious plan is: keep
everything, and seal the data key again with X-Wing. Quick, small, and **wrong**.

Think like the attacker from chapter 9. They copied the database last year. In that copy, the data key is in an X25519
envelope. One day they open it. If you kept the *same* data key, it also opens everything you have written since.

> **Sealing the same key again fixes nothing. Make a new data key.**

Even then, the old copy still opens to the *old* secrets. No migration can reach a copy that someone already has. Only changing the
secret itself, at the database or service it belongs to, helps with that. Saying so openly is part of the job.

## Decisions, and why

These came up while building Envi's migration. Each is a good answer to "tell me about a hard technical decision".

| Question | Decision | Why |
|---|---|---|
| Which algorithm? | X-Wing | Safe if either half holds. One published design, instead of our own mix |
| Keep the data keys? | No, make new ones | An old copy would open new data |
| Derive the new private key from the old? | Never | Break the old one, follow the derivation, get the new one |
| How do people get new keys? | The next time they use Envi | Their private key is locked with their password. No script can open it |
| How do we tell old boxes from new? | A header, `envi-xw1` | Trying both hides errors, and lets an attacker choose the weaker one |
| Old apps still installed? | They can read, but not write until updated | Nobody is locked out in the middle of a working day |
| When does writing switch over? | A flag in the database, after every reader understands both | An old server mustn't meet a box it can't open |
| How is the script made safe? | Dry run, one project at a time, checks each value, refuses until the database's name is typed | A command meant for a copy must not reach the real one |
| Where is it tested? | On a local rehearsal first, then a copy, and only then the real database | You find the surprises where they don't hurt |

## The order that avoids pain

1. **Read both.** Every program learns the new format. Nothing writes it yet.
2. **Switch.** Start writing the new format. After this, there's no going back to the old version.
3. **Convert.** Re-encrypt old data with new data keys.
4. **Check.** Count what is still old. The work is finished when the count says so, not when the code is merged.
5. **Remove** the old path.

This order fits almost any change of format, not only cryptography.

### How it went

Envi Secrets ran steps 1 to 4 on its real database on 25 December 2026. The whole run took about ten minutes, with the
service up. It gave the same counts as the rehearsal on the copy, and afterwards every value was opened again to prove it.
Two things to notice:

- **People finish later.** Their own keys change the next time they sign in, because only they can open the old ones. So
  step 5 has to wait, and the script gets run again some days later.
- **The rehearsal paid off.** A few environments failed on the copy because a setting for an outside service was missing.
  When the same ones failed on the real run, that was expected, and nobody had to guess at midnight.

## Run it

```bash
go run ./12-envelopes-and-migration
```

It plays the attacker with an old copy, first against the quick wrong fix, then the right one.

## Your turn

Write `Rekey`: one function that does both jobs, removing a person and migrating a project.

```bash
go test ./12-envelopes-and-migration/exercise
```

## Interview questions

<details><summary>What is envelope encryption, and why use it?</summary>

Encrypt data with a data key, then encrypt the data key for each person or master key. Sharing means one small envelope rather than
encrypting all the data again, big data uses fast symmetric encryption, and each layer can be changed on its own. Cloud key
services work the same way.
</details>

<details><summary>How do you remove someone's access?</summary>

Deleting their envelope only stops them from getting the key again. Make a new data key, encrypt everything again, and give envelopes to those who
stay. Also change the secrets they already saw.
</details>

<details><summary>Describe a post-quantum migration.</summary>

Inventory first, then sort by "can it be collected today" and "how long does it matter". Choose a hybrid. Teach all readers both
formats, then switch the writers, then re-encrypt with new data keys, not just new wraps. Rehearse on a copy, verify every value,
count what's left, and be open about old copies that you can't fix.
</details>

<details><summary>What was the hardest part?</summary>

Not the algorithm, which is a library call. It's everything around it: old clients, people who are away, keys that only a password opens, public keys
that no longer fit in 32 bytes, and knowing when you're done.
</details>

<details><summary>What is still not protected?</summary>

Always have an answer to this one. Here: copies made before the change, signatures that are still ordinary, and the fact that no outside expert has
reviewed it yet.
</details>

## Telling your own story

If you have done something like this, be exact about which parts were yours, and say so when you used an AI agent. Then expect
"why?" after every sentence. If you can fill in the *Why* column above from memory, you're ready.

## In 30 seconds

> We encrypt data once with a data key, and seal that key to each person. The seals used X25519, so a quantum computer could open old
> copies. The change moves the seals to a hybrid of X25519 and ML-KEM, and makes new data keys, because sealing the same key again would leave new data open to
> anyone with an old copy. The algorithm is the easy part. Old clients, live data and proving that it's finished are the real work.

Back to [the course](../README.md)
