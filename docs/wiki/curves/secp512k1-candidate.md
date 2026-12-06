---
title: 512-bit candidate (c = 314,258,493)
type: curve
updated: 2026-12-05
sources: [cmd/k384/main.go, docs/raw/data/p512-c-upto-1e9-pmod4-3.tsv, docs/raw/2026-12-05-p512-check.gp, docs/raw/2026-12-05-p512-check.out, docs/raw/2026-12-05-p512-embedding.gp, docs/raw/2026-12-05-p512-embedding.out]
---

# 512-bit candidate (c = 314,258,493)

`y² = x³ + 7` over `p = 2⁵¹² − 314,258,493`. This is the first hit of the
[main curve](secp384k1.md)'s rule when the field is 512 bits wide instead of
384. It's a candidate only: the Go package doesn't implement it, and nothing
about it is proven in Lean.

## Parameters

The block below is the output of
`go run ./cmd/k384 params -k 512 -c 314258493 -b 7`.

```text
p       = 0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffed44cbc3
p mod 4 = 3, p mod 3 = 1
b       = 7
n       = 0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffedd2794cdfcf7475fffe2f922d0c8587e7602d68aa9a8c11986d52c874fa9b077 (512 bits, n<p: true)
2^k - n = 257 bits
Gx      = 0x2
Gy      = 0x53bc462c8af1c5d62098452ac975a06c798d8c3dd42a932a2d374c5aad56c4b98fa5d711260d7e512638b64251cf3b6fca419413c12543cbdcc79b77896b4de2
twist   = 3 * (511-bit remainder, prime: true)
embedding degree > 100000: true
beta    = 0x6e2d97a3412465768bd58d01498bca70c46da16f0793456bfcb09cef8d6bd8b7d0a9b41c4bc17716868276084804a246f4d83ff18b017f66924fa0af5853a859
lambda  = 0x7cff05120594f77deddfd9793d9cd4a313b88e2a274a43da68aff4ffd25221d7d0221b22cac5d3bb2afa1d29adb57751b452b1955d9e7cf9aa021a57fcd312bf
A       = (10757606985822126192405284167086173927302884955418743714704769684702403157390, -110037890918671095771560191137923857021716177644500890246470457478209675288623)
B       = (120795497904493221963965475305010030949019062599919633961175227162912078446013, 10757606985822126192405284167086173927302884955418743714704769684702403157390)
split halves are below 2^256 in magnitude
cycle partner: y^2 = x^3 + 7 over F_n has p points
```

## Why this one

The rule is the main curve's with 384 replaced by 512: scan `p = 2⁵¹² − c`
upward in `c`, and stop when `p` is prime with `p ≡ 7 (mod 12)`, the curve
`y² = x³ + 7` has a 512-bit prime order, and the quadratic twist has order 3
times a prime. See [selection rules](../concepts/selection-rules.md). The
scan covered every `c` with `p ≡ 3 (mod 4)` up to 10⁹
([search data](../sources/search-data.md)).

The fold constant is `0x12bb343d`, 29 bits, so reduction modulo `p` is still
a single-word multiply. `2⁵¹² − n` has 257 bits, one more than half the
width, which is the same shape as the main curve's 193.

## How it compares with the main curve

| Property | This curve | secp384k1 |
|---|---|---|
| `p mod 12` | 7 | 7 |
| Group order | 512-bit prime, cofactor 1, below `p` | 384-bit prime, cofactor 1, below `p` |
| Quadratic twist | 3 × P511 | 3 × P383 |
| GLV split halves | below 2²⁵⁶ | below 2¹⁹² |
| `p mod 8` | 3 | 7 |
| Generator | `x = 2` | `x = 1` |
| 2-cycle partner | `y² = x³ + 7` over F_n | `y² = x³ + 5` over F_n |
| Embedding degree | `n − 1`, checked by PARI/GP | `n − 1`, proven in Lean |

Two is not a square when `p ≡ 3 (mod 8)`, so `1 + 7 = 8` isn't one either
and `x = 1` is not on the curve. The generator is the point with the smallest
`x` that is, which is `x = 2`.

The [2-cycle partner](../concepts/two-cycle.md) has `b = 7` as well, the way
secq256k1 pairs with secp256k1. At 384 bits that takes a different `c` from
the main curve's. Here the first hit of the plain rule already has it.

The embedding degree is `n − 1`, the maximum: `p` is a primitive root
modulo `n`. Showing that needs the factorization of `n − 1`, which is

```text
2 · 3⁵ · 7 · 23 · 78250720033 · 5587858183433 · 10707210077374529
  · 505473322509574649 · P306
```

where P306 is a 306-bit prime. GMP-ECM pulled out the 54-bit factor at
`B1 = 10⁵` in about a second, and PARI/GP's `factor` then finished the rest.
The script `docs/raw/2026-12-05-p512-embedding.gp` proves each factor prime
with `isprime`, checks the product, and checks that `p` raised to
`(n − 1)/q` is not 1 modulo `n` for every prime factor `q`. Its output is
beside it. This is a PARI/GP check, not a Lean proof. A pairing would map the
curve into a field whose elements take more than 2⁵²⁰ bits to write down, so
the MOV and Frey-Rück reductions don't apply.

## What was checked

`k384 params` derives the order from the
[CM formulas](../concepts/cm-order-computation.md), confirms it with a point
of that order, and checks the GLV constants and the split bound with exact
integers.

A separate PARI/GP script, `docs/raw/2026-12-05-p512-check.gp`, was run once
and its output is beside it. `isprime` proves `p`, `n` and the twist's
511-bit factor prime. `n·G` is the identity and `ellcard` returns `n`. A
random point on the twist is killed by three times the 511-bit prime and not
by `n`. A random point of `y² = x³ + 7` over F_n is killed by `p`. The
script also factors the other five orders of `j = 0` curves over this field
up to 10⁶: every one has a small factor, the same as at 384 bits, so an
implementation has to validate points.

## What it would cost

Keys would be 64 bytes x-only or 65 compressed, and signatures 128 bytes.
The field takes eight 64-bit limbs instead of six, so the limb code, the
[inverse](../implementation/inversion.md)'s batch count and every
[limb proof](../verification/limb-proofs.md) would have to be redone at the
new width. No timing exists. Schoolbook multiplication grows with the square
of the limb count and scalars get a third longer, which suggests a point
multiplication around 2.4 times the cost of secp384k1's. That figure is an
estimate from operation counts, not a measurement.

## Other full-rule hits

Seven values of `c` below 10⁹ pass the whole rule: 314,258,493, 322,521,573,
427,918,449, 660,814,437, 694,609,125, 781,994,013 and 954,158,817.
