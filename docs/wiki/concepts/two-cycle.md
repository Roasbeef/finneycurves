---
title: 2-cycle partner curves
type: concept
updated: 2026-12-06
sources: [cmd/k384/main.go, docs/raw/data/p384-cycle-b7.tsv]
---

# 2-cycle partner curves

secp256k1 has a partner, usually called secq256k1: a curve over the field of
size `n` that has exactly `p` points. The two form a cycle, where each
curve's scalar field is the other's base field. That's what lets a proof
system do arithmetic about one curve natively inside the other.

The project nicknames the partners after the first name of the person its
curves are named for. Finney-384 has the partner Hal-384, and Finney-512 has
Hal-512. Finney is the curve that carries keys and signatures; Hal is the one
a proof system uses to reason about it. The names are a convention chosen on
2026-12-06, and only the Finney curves are implemented.

Every candidate here has such a partner, and it has the same shape. If
`y² = x³ + b` over F_p has prime order `n`, then `n` is itself a prime
congruent to 1 modulo 3, and among the six orders of the curves
`y² = x³ + b'` over F_n one is `p`. This follows from the
[CM structure](cm-order-computation.md). Let `π` be the Frobenius element of
norm `p` in the Eisenstein integers, so `n` is the norm of `π − 1`. Then
`π' = 1 − π` has norm `n`, and the curve over F_n whose Frobenius is `π'` has
order equal to the norm of `π' − 1 = −π`, which is `p`.

`k384 params` finds the smallest such `b'` by running the order computation
over F_n:

| Curve | Partner over F_n |
|---|---|
| [secp384k1](../curves/secp384k1.md) | `y² = x³ + 5` |
| [smallest-c](../curves/smallest-c.md) | `y² = x³ + 2` |
| [twist-optimal, b = 11](../curves/twist-optimal-b11.md) | `y² = x³ + 10` |
| secp256k1, as a check | `y² = x³ + 7` |

The secp256k1 row matches the known secq256k1.

## Requiring a secq-shaped partner

Since the partner always exists and always has prime order `p`, asking for
"a cycle of primes" adds nothing to the [selection rules](selection-rules.md).
What can be asked for is the partner's shape. secq256k1 is the same equation
as secp256k1, `y² = x³ + 7`, over the other field. The main curve doesn't
have that: its partner needs `b' = 5`, and `y² = x³ + 7` over F_n has a
different order.

`k384 cycle` re-reads the search output and, for each 384-bit prime-order
curve with `b = 7`, reports the partner: the smallest `b'`, whether `b' = 7`
works, and how the partner's own twist factors. The output is
`docs/raw/data/p384-cycle-b7.tsv`.

```sh
go run ./cmd/k384 cycle docs/raw/data/p384-c-upto-1e8.tsv \
    docs/raw/data/p384-c-1e8-to-1e9-pmod4-3.tsv
```

Of the 1,843 such curves with `p ≡ 3 (mod 4)` and `c` below 10⁹, 657 have a
partner with `b' = 7`. Adding that requirement to each rule gives:

| Rule | First c | Twist | Partner's twist |
|---|---:|---|---|
| Main rule (twist = 3 × prime), and partner is `y² = x³ + 7` | 280,709,265 | 3 × P383 | 3·7²·11²·13·13591 × P353 |
| Original rule (twist cofactor at most 9), and partner is `y² = x³ + 7` | 464,289 | 9 × P381 | 568,776,234,933 × a 345-bit composite |
| Partner is `y² = x³ + 7` with twist 3 × prime, no rule for the main twist | 7,969,653 | 237 × a 377-bit composite | 3 × P383 |

`c = 280,709,265` is the next twist-optimal `b = 7` curve after the main
one, so the secq-shaped rule costs one step in the scan. The
[smallest-c curve](../curves/smallest-c.md) already has a `b' = 7` partner.
No curve below 10⁹ has both twists at 3 × prime together with `b = b' = 7`.
The closest is `c = 280,709,265` itself, whose partner twist has a 353-bit
prime factor.

For the main curve, the partner `y² = x³ + 5` over F_n has a twist of order
`3·31·127` times a 371-bit composite.

The project has not changed its main curve on account of this. Whether a
`b' = 7` partner is worth moving to `c = 280,709,265` is an open choice
([open questions](../open-questions.md)).

Nothing in the repo implements a partner curve. The field F_n has no pseudo-Mersenne shape, so
arithmetic there would use the
[complement-based reduction](../implementation/scalar-arithmetic.md) that
scalars already use.

## At 512 bits

The [512-bit candidate](../curves/secp512k1-candidate.md),
`p = 2⁵¹² − 314,258,493`, has `y² = x³ + 7` over F_n as its partner. It is
the first hit of the main rule at that width, so no second rule is needed to
get a secq-shaped pair there. `k384 params` reports the partner and a PARI/GP
run confirms a random partner point is killed by `p`.
