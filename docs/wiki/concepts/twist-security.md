---
title: Twist security and the cofactor floor of 3
type: concept
updated: 2026-12-17
sources: [docs/raw/data/p384-c-upto-1e8.tsv, docs/raw/2026-12-05-implementation-review.md, docs/raw/2026-12-17-six-twists.out, docs/raw/2026-12-17-six-twists-orders.gp]
---

# Twist security and the cofactor floor of 3

## Why the twist matters

The quadratic twist of `y² = x³ + b` is the curve that picks up exactly the
`x` values the original curve misses. A protocol that takes an x-coordinate
from a peer and never checks that it lifts to a point on the right curve may
end up doing a secret scalar multiplication on the twist. If the twist's
order has small factors, the peer can learn the secret modulo each of them.

A BIP340-style verifier already checks that the x-coordinate lifts, so
signatures aren't affected. Single-coordinate ECDH is where this bites. A
twist whose order is a small cofactor times a large prime leaves the attacker
almost nothing.

That argument needs a qualifier. A bad x-coordinate lands on the quadratic
twist only when the scalar multiplication is an x-only ladder, and curves of
this shape have no efficient one. Code that decompresses `x` to `(x, y)` and
skips the check, or that accepts an unchecked `(x, y)`, can end up on any of
[the other four twists](#the-other-four-twists) as well. The quadratic twist
is one wrong curve out of five.

## The floor

For these curves the twist can't have prime order. The best possible is 3
times a prime.

Take a prime-order curve with trace `t`, so `n = p + 1 − t`, and its
quadratic twist has `n' = p + 1 + t` points. From the
[CM decomposition](cm-order-computation.md) `p = x² + 3y²`, we get
`p ≡ x² ≡ 1 (mod 3)`, so `x` isn't divisible by 3. Each of the six possible
traces is congruent to `±x` or `±2x` modulo 3, so `t² ≡ 1`. Then

```text
n·n' = (p + 1)² − t² ≡ 4 − 1 ≡ 0 (mod 3)
```

So 3 divides `n` or `n'`, and it can't be the prime `n`.

The independent review checked this argument
([review summary](../sources/implementation-review.md)). The scan data agrees
with it: across the 4,278 prime-order curves with `c` up to 10⁸, no twist
order is free of small factors, and 3 is the smallest small-factor part seen
(404 times).

## How rare the optimum is

Getting a twist of exactly 3 times a prime is much rarer than getting a prime
group order. Of the 2,125 curves in that scan with a 384-bit prime order,
14 have a twist of 3 times a prime. In the second scan
(`p ≡ 3 (mod 4)`, `c` from 10⁸ to 10⁹) there are 65.

## Where each candidate stands

| Curve | Twist order |
|---|---|
| [secp384k1](../curves/secp384k1.md) | 3 × P383 |
| [twist-optimal, b = 11](../curves/twist-optimal-b11.md) | 3 × P383 |
| [smallest-c](../curves/smallest-c.md) | 9 × P381 |
| [Lean-certified](../curves/lean-certified.md) | 160,329 × P367 |
| secp256k1, for comparison | 3² · 13² · 3319 · 22639 × P220 |

The secp256k1 row comes from `go run ./cmd/k384 params -k 256 -m 32 -c 977`.
Going from a cofactor of 9 to 3 is worth about one bit, so the practical gap
between the first three rows is nil. The point of insisting on 3 is that it
makes the [selection rule](selection-rules.md) free of a cutoff.

## The other four twists

A curve with `j = 0` has six twists, not two. Every `y² = x³ + b'` with
`b' ≠ 0` over the same field is one of them, and which one depends only on
the class of `b'/b` modulo sixth powers. With `4p = t² + 3v²`, the six orders
are `p + 1 ∓ t` and `p + 1 ∓ (t ± 3v)/2`. The first pair is the curve and its
quadratic twist. The other four are the cubic and sextic twists, and the
[selection rules](selection-rules.md) say nothing about them.

The addition and doubling formulas for these curves never use `b`. A point
`(x, y)` that isn't on the curve is on `y² = x³ + (y² − x³)`, and the code
will compute correct multiples of it there. So an attacker who can get a
secret scalar multiplied by an unchecked point picks points of small prime
order on the wrong twists, learns the secret modulo each prime, and finishes
with a kangaroo search over what is left. This is the invalid-curve attack,
and twist security in the usual sense does nothing against it.

The six orders of each curve were computed with PARI/GP 2.15.4, each
confirmed by finding a `b'` on which random points are killed by that order,
and then factored by trial division and GMP-ECM. `P` is a prime of that many
bits and `C` a composite that ECM didn't split.

| Twist | Finney-384 | Finney-512 |
|---|---|---|
| Curve | P384 | P512 |
| Quadratic | 3 · P383 | 3 · P511 |
| Third | 3² · 7² · 13 · 31 · 37 · 10453 · 93215080963 · 105430414006518738948473647 · P226 | 3 · 7² · 43 · 211 · C492 |
| Fourth | 8485891 · 4526357559393266750105179 · C280 | 13 · 19 · 37 · 163 · 11410250862857779 · 84714132793495646173 · P372 |
| Fifth | 2² · 3 · 7 · 6763 · 22153 · P351 | 2² · 3⁷ · 23² · 643 · 36067 · 12226423366115281 · P412 |
| Sixth | 2² · 19 · 6229957 · 1340175478127102933123239 · P276 | 2² · 61 · 1933 · C494 |

The cost estimate below adds the square roots of the primes used to the
square root of the part of `n` they leave uncovered, and takes the cheapest
choice. It assumes the attacker sees enough of each result to solve a
discrete log in the small subgroup. It is an estimate from the factors
found, and a factor ECM missed would lower it.

| Curve | Estimated cost | Primes used | Largest |
|---|---:|---:|---:|
| secp256k1 | 2^22.3 | 14 | 45 bits |
| Finney-384 | 2^41.7 | 15 | 82 bits |
| bk383 | 2^79.3 | 16 | 73 bits |
| bk511 | 2^48.1 | 17 | 97 bits |
| Finney-512 | 2^127.1 | 17 | 67 bits |

bk383 and bk511 are the curves of `rbitcoin-org/libbkcurves`, included
because the 2^48 figure for bk511 was reported by a reader, and this run
reproduces it. The Finney-512 figure rests on C492 and C494 having no prime
factor below roughly 250 bits. ECM ran 450 curves at `B1 = 250000` on each,
which makes factors below about 100 bits unlikely and says nothing above
that. A 120-bit factor in either would bring the estimate down to about
2^67.

What this means for the project. Nothing in the Go code is exposed: there is
no ECDH, and public keys only enter through `LiftX`, which rejects an `x`
that doesn't lift. But "twist = 3 × prime" doesn't make a curve safe against
unchecked points. Finney-384 is about as weak there as any `j = 0` curve
picked without regard to the other twists, and Finney-512 looks stronger by
chance, not by rule. A rule that wanted this property would have to score
all five wrong twists, which brings back a tunable threshold. Whether that
is worth doing is an [open question](../open-questions.md).

## A note on the data columns

In the search output, the twist order is split into the product of its prime
factors below 2¹⁶ and whatever is left, and the tool reports whether the
rest is prime. "Twist = 3 × prime" in the tables means small part 3 and a
prime rest.
