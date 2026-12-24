# 9. Harvest now, decrypt later

If the machine doesn't exist, why change anything now? This chapter is the answer, and it's the one that matters most in a
conversation with people who make decisions.

## The attack has two halves

1. **Today:** copy encrypted data. Record traffic, steal a backup. Nothing needs to be broken.
2. **Later:** when a machine exists, open it.

The first half works today and leaves no trace. So for data that must stay secret for a long time, the danger has already started.

## Encryption and signatures are different

| | Encryption | Signatures |
|---|---|---|
| The attack | Record now, open later | Forge something, once the machine exists |
| Does old data suffer? | Yes, all of it | Mostly no. A forgery made in 2040 doesn't change a sign-in from 2026 |
| Urgency | **Now** | Before the machine arrives |

The exception is a signature key that must be trusted for many years and is hard to replace, such as one built into a car or a
satellite. Those need attention early.

## Mosca's rule

Michele Mosca put it as a simple sum:

```
x = years your data must stay secret
y = years you need to change your systems
z = years until the machine exists

if x + y > z, you're already late
```

You don't know z. You do know x and y. Medical records: x is a lifetime. A sign-in token: x is ten minutes.

## Which data first?

Ask three questions about each use:

1. Is it broken by Shor? AES alone isn't, so leave it.
2. Can someone collect it today? Data on the network, in backups, on stolen disks.
3. How long does it matter?

Long-lived secrets behind public-key encryption come first. Short-lived signatures come last.

## The deadlines people mention

NIST's transition plan, [IR 8547](https://csrc.nist.gov/pubs/ir/8547/final), final since October 2026: RSA, Diffie-Hellman and
elliptic curves are **deprecated after 2030** and **not allowed after 2035**, under NIST's standards. The most sensitive US federal
systems have to change their key exchange by the end of 2030. It's a US rule, but the industry follows.

## Making an inventory

You can't change what you can't find. List every use of cryptography, what it protects, for how long, and who can change it.
That list is a **cryptography bill of materials**, or CBOM. The usual shock is how much sits in places you don't control:
databases, cloud services, payment providers.

## Run it

```bash
go run ./09-harvest-now-decrypt-later
```

It applies Mosca's rule to six kinds of data, for three guesses about when the machine arrives.

## Your turn

Write the triage: given an inventory, say what to do first.

```bash
go test ./09-harvest-now-decrypt-later/exercise
```

## Interview questions

<details><summary>Quantum computers can't break anything yet. Why spend money now?</summary>

Because encrypted data can be copied today and opened later. If data must stay secret for 15 years and the change takes 5, a machine in
under 20 years is already a problem. The cost of the change also spreads better if it starts early.
</details>

<details><summary>What would you migrate first?</summary>

Stored or transmitted data that is protected by RSA or elliptic curves, that someone could copy today, and that matters for years. Then
key exchange in transit, often by turning on hybrid TLS. Then long-lived signing keys. Short-lived tokens last.
</details>

<details><summary>Why are signatures less urgent?</summary>

A forged signature needs the machine at the time of the forgery. Checks that were done before then stay valid. Recorded encryption can be
opened whenever the machine arrives.
</details>

<details><summary>What is crypto agility?</summary>

Being able to change algorithms without rebuilding everything: versioned formats, keys and algorithms in one place, code that reads
old and new, and an inventory that says where everything is.
</details>

## In 30 seconds

> The risk isn't only the day the machine arrives. Attackers can copy encrypted data now and open it then. Mosca's rule: if how long
> the data must stay secret, plus how long the change takes, is more than the time we have, we're late. So long-lived encrypted data
> goes first, and signatures can mostly wait.

Next: [10. ML-KEM](../10-ml-kem/)
