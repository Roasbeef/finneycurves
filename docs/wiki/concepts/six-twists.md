---
title: The six twists and invalid-curve attacks
type: concept
updated: 2026-12-23
sources: [docs/raw/2026-12-17-six-twists.out, docs/raw/2026-12-17-six-twists-scan.out, docs/raw/data/six-twists-tier1.tsv, docs/raw/data/six-twists-scored.tsv, docs/raw/2026-12-17-six-twists-orders.gp, docs/raw/2026-12-17-six-twists-scan-cost.py]
---

# The six twists and invalid-curve attacks

## Six twists, not two

A curve with `j = 0` has six twists. Every `y² = x³ + b'` with `b' ≠ 0` over
the same field is one of them, and which one depends only on the class of
`b'/b` modulo sixth powers. With `4p = t² + 3v²`, the six orders are
`p + 1 ∓ t` and `p + 1 ∓ (t ± 3v)/2`. The first pair is the curve and its
[quadratic twist](twist-security.md). The other four are the cubic and sextic
twists, and the [selection rules](selection-rules.md) say nothing about them.

The addition and doubling formulas for these curves never use `b`. A point
`(x, y)` that isn't on the curve is on `y² = x³ + (y² − x³)`, and the code
will compute correct multiples of it there. So an attacker who can get a
secret scalar multiplied by an unchecked point picks points of small prime
order on the wrong twists, learns the secret modulo each, and finishes with a
kangaroo search over what is left. This is the invalid-curve attack. Twist
security in the usual sense does nothing against it, because the quadratic
twist is only one of the five wrong curves.

Nothing in the Go code is exposed. There is no ECDH, and public keys only
enter through `LiftX`, which rejects an `x` that doesn't lift. This page is
about what the selection rule does and doesn't buy.

## Forced factors

When the curve has prime order, the five wrong twists carry forced factors
of 3, 3, 4 and 12, with one twist free of any. The reason is torsion: `b'` a
square gives the point `(0, √b')` of order 3, and `b'` a cube gives all three
points of order 2. That is argued, not proven here, but the scan agrees with
it: in all 17,493 rows the quadratic twist is divisible by 3, and the other
four are divisible by exactly nothing, 3, 4 and 12 in some order. So the best
possible curve would have wrong twists of 3, 3, 4 and 12 times a prime and
one prime. No row in the scans comes close to that.

## The main curves

The six orders were computed with PARI/GP 2.15.4, each confirmed by finding
a `b'` on which random points are killed by that order, then factored by
trial division and GMP-ECM (450 curves at `B1 = 250000` on what was left).
`P` is a prime of that many bits and `C` a composite ECM didn't split.

| Twist | Finney-384 | Finney-512 |
|---|---|---|
| Curve | P384 | P512 |
| Quadratic | 3 · P383 | 3 · P511 |
| Third | 3² · 7² · 13 · 31 · 37 · 10453 · 93215080963 · 105430414006518738948473647 · P226 | 3 · 7² · 43 · 211 · C492 |
| Fourth | 8485891 · 4526357559393266750105179 · C280 | 13 · 19 · 37 · 163 · 11410250862857779 · 84714132793495646173 · P372 |
| Fifth | 2² · 3 · 7 · 6763 · 22153 · P351 | 2² · 3⁷ · 23² · 643 · 36067 · 12226423366115281 · P412 |
| Sixth | 2² · 19 · 6229957 · 1340175478127102933123239 · P276 | 2² · 61 · 1933 · C494 |

## The cost estimate

The estimate takes the known prime powers of the five wrong twists in
increasing order, charges `e·√ℓ` for each `ℓᵉ` used, adds the square root of
the part of `n` left uncovered, and keeps the cheapest choice. It favours
the attacker in two ways: every odd prime power is assumed fully usable, and
the attacker is assumed to see enough of each result to solve a discrete log
in the small subgroup. For 2, one factor is dropped when 4 divides the
order, since the 2-torsion is then not cyclic. The code is
`docs/raw/2026-12-17-six-twists-scan-cost.py`.

The number is only exact when every cofactor is prime. An unfactored
composite can hide a prime that lowers it, and anyone serious can factor a
composite of this size with the number field sieve, which wasn't run here.

| Curve | Estimated cost | Prime powers used | Largest prime | Fully factored |
|---|---:|---:|---:|---|
| secp256k1 | 2^22.3 | 14 | 45 bits | no |
| Finney-384 | 2^41.6 | 15 | 82 bits | no |
| bk511 | 2^48.1 | 17 | 97 bits | no |
| bk383 | 2^69.5 | 16 | 73 bits | no |
| Finney-512 | 2^118.6 | 17 | 67 bits | no |

bk383 and bk511 are the curves of `rbitcoin-org/libbkcurves`. A reader
reported 2^48 for bk511, and this run reproduces it. The Finney-512 figure
rests on C492 and C494 having no usable factor, which ECM can't establish. A
120-bit factor in either would bring it down to roughly 2^60. An earlier
version of this table counted distinct primes only and gave 2^41.7, 2^79.3
and 2^127.1 for Finney-384, bk383 and Finney-512; that output is kept in
`docs/raw/2026-12-17-six-twists.out`.

## Scoring the scans

Every prime-order row with `n < p` in the three main scan files was scored:
11,531 rows at 384 bits and 5,962 at 512. The first pass removed factors
below 2²⁰ from each of the five wrong-twist orders and tested what was left
for primality. The result is in `docs/raw/data/six-twists-tier1.tsv`.

| Wrong twists with a prime rest | 384-bit rows | 512-bit rows |
|---:|---:|---:|
| 0 | 6,873 | 4,107 |
| 1 | 3,757 | 1,577 |
| 2 | 809 | 255 |
| 3 | 89 | 22 |
| 4 | 3 | 1 |
| 5 | 0 | 0 |

No row has all five. The 115 rows with three or more, and the first hit of
each existing rule, went through ECM (up to 100 curves at `B1 = 50000`) on
their composite rests. That pass is lighter than the one above: it leaves
Finney-384 at 2^116.8, where the deeper pass found three more primes and
2^41.6. So a row that still has an unfactored composite can't be ranked, and
only the fully factored rows mean anything. There are 20 at 384 bits and 3
at 512. The full list is in `docs/raw/data/six-twists-scored.tsv`. The best:

| Bits | c | b | p mod 4 | Quadratic twist | Estimated cost |
|---:|---:|---:|---:|---|---:|
| 384 | 326,392,185 | 7 | 3 | 3² · P381 | 2^115.9 |
| 384 | 489,345,033 | 5 | 3 | 3 · 48265573 · P357 | 2^107.6 |
| 384 | 303,472,689 | 3 | 3 | has a 71-bit prime factor | 2^103.7 |
| 384 | 440,231,997 | 2 | 3 | 3² · 13 · 43 · 127 · 7129 · P352 | 2^102.3 |
| 512 | 462,796,353 | 3 | 3 | 3² · P509 | 2^187.9 |
| 512 | 477,179,073 | 5 | 3 | has 61-bit and 68-bit prime factors | 2^143.1 |
| 512 | 343,399,749 | 7 | 3 | 3 · 19 · 2713 · P495 | 2^113.3 |

The two rows worth a second look are the first and the fifth.

`c = 326,392,185` ([parameters](../curves/invalid-point-lead.md)) is a 384-bit `b = 7` curve with `p ≡ 3 (mod 4)` and a
quadratic twist of 9 times a prime, so it meets the
[original rule](selection-rules.md) but not the main one. Its other twists
are `2² · 3 · 5² · 7³ · 19 · 44449 · P348`, `2² · 43 · 2851 · P366`,
`3 · 13 · 109 · 104809884651800723356933 · P296` and `13² · 211 · P369`.
PARI/GP's `isprime` proves every large factor prime.

`c = 462,796,353` is a 512-bit curve with `b = 3`, not 7, and a quadratic
twist of 9 times a prime. Its other twists are `3 · 963979 · P491`,
`19 · 6043 · P496`, `2² · 3 · 7 · 37 · 181 · P493` and
`2² · 7² · 577 · 658057 · 398919775226989 · P428`, all proven the same way.

Neither is the first hit of a stated rule. They are the best-scoring rows
among those that happened to factor completely, in a scan that stopped at
`c = 10⁹`, and an unresolved row could beat either. They are not adopted and
have had none of the checks the main curves have (Lean, `k384 verify`,
embedding degree beyond the scan's own check). They show that a curve
meeting a conventional twist requirement and resisting unchecked points to
well past 2^100 exists within the scanned range, which is the reader's
claim. What rule would select one is an [open question](../open-questions.md).

## Against SafeCurves

SafeCurves asks for a quadratic twist with a rho cost of about 2^100, and
says twist security only helps when the scalar multiplication is a
single-coordinate ladder. Otherwise it asks for point validation. So the
main rule here is far stricter than SafeCurves on one twist and silent on the
four it doesn't consider, since its curves aren't `j = 0`. Any `j = 0` curve
also fails its discriminant, ladder and completeness criteria, as secp256k1
does.
