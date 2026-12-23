---
title: Lead from the six-twist scoring (c = 326,392,185)
type: curve
updated: 2026-12-23
sources: [cmd/k384/main.go, docs/raw/data/six-twists-scored.tsv, docs/raw/2026-12-17-six-twists-scan.out]
---

# Lead from the six-twist scoring (c = 326,392,185)

`y² = x³ + 7` over `p = 2³⁸⁴ − 326,392,185`. This is not a candidate. It is
the best-scoring fully factored row from
[scoring every scanned curve on all six twists](../concepts/six-twists.md),
recorded so the parameters don't have to be recomputed.

## Parameters

The block below is the output of `go run ./cmd/k384 params -c 326392185 -b 7`.

```text
p       = 0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffec8ba687
p mod 4 = 3, p mod 3 = 1
b       = 7
n       = 0xfffffffffffffffffffffffffffffffffffffffffffffffe6697d14ae7cdc0d2533ac1d53f58b43f6effc13523e7f9dd (384 bits, n<p: true)
2^k - n = 193 bits
Gx      = 0x1
Gy      = 0x3d4e76185b78a9b05a9d9e8815f7603ba8b317e3f95c999bdfab2a549fbe68886a023dd4c56915c2535ac25bf07d8ff7
twist   = 9 * (381-bit remainder, prime: true)
embedding degree > 100000: true
beta    = 0x6632c11d53baa93255f6f9792bce9079c783b75834dacf6f487b8917e27f48ea8c4e42b2f6ac99ac8f3f0d2c5146b1cc
lambda  = 0x1bfd16f72aa07212f440b47f3527def495cb97a02bfa251f996d0d8f705a7639c53d72bf3bccfd0e64b15cbea6ed28e3
A       = (2843042290427319913205988010026408464343463813264131120829, -4352544934900579025246639393484008512754226144098796891951)
B       = (7195587225327898938452627403510416977097689957362928012780, 2843042290427319913205988010026408464343463813264131120829)
split halves are below 2^192 in magnitude
cycle partner: y^2 = x^3 + 2 over F_n has p points
```

## What it has

A 384-bit prime order, `p ≡ 3 (mod 4)`, `b = 7`, and a quadratic twist of 9
times a 381-bit prime. That meets the original rule on the
[selection rules](../concepts/selection-rules.md) page, whose first hit is
the [smallest-c curve](smallest-c.md), and misses the main rule, which wants
exactly 3.

Its other four twists are `2² · 3 · 5² · 7³ · 19 · 44449 · P348`,
`2² · 43 · 2851 · P366`, `3 · 13 · 109 · 104809884651800723356933 · P296`
and `13² · 211 · P369`. PARI/GP's `isprime` proves each large factor prime.
The estimated cost of an invalid-curve attack is 2^115.9, against 2^41.6 for
the [main curve](secp384k1.md). Because every cofactor is prime, that figure
is exact under the cost model, which is not true of the main curve's.

## What it lacks

A rule. Nothing selects this curve except "best score among the rows up to
`c = 10⁹` that happened to factor completely", and a row with an unfactored
composite could beat it. It also has none of the main curve's checks: no
Lean proof of the order, no `k384 verify` run, no exact embedding degree,
and the Go code doesn't implement it.

The property it wins on only matters when a secret is multiplied by a point
nobody checked. Bitcoin-style code decompresses and checks every point, and
then no twist order matters at all. So this curve is evidence that such
curves exist in the scanned range, and a starting point if an all-twists
rule is ever written. It is not an argument for switching.
