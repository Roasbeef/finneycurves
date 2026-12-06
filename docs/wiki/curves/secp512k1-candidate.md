---
title: 512-bit candidate (c = 314,258,493)
type: curve
updated: 2026-12-06
sources: [secp512k1/field.go, cmd/k384/main.go, docs/raw/data/p512-c-upto-1e9-pmod4-3.tsv, docs/raw/2026-12-05-p512-check.gp, docs/raw/2026-12-05-p512-check.out, docs/raw/2026-12-05-p512-embedding.gp, docs/raw/2026-12-05-p512-embedding.out, lean/K512/Curve.lean, lean/K512/Glv.lean, lean/scripts/gen_k512.py, verify.gp]
---

# 512-bit candidate (c = 314,258,493)

`y² = x³ + 7` over `p = 2⁵¹² − 314,258,493`. This is the first hit of the
[main curve](secp384k1.md)'s rule when the field is 512 bits wide instead of
384. It's a candidate, not the project's main curve. Its parameters are
proven in Lean and checked by `verify.gp`, as described below, and the
[eight-limb package](../implementation/secp512k1-package.md) in `secp512k1/`
implements it.

Its nickname is **Finney-512**, and the main curve is
[Finney-384](secp384k1.md). That page gives the reason for the name. The
[2-cycle partner](../concepts/two-cycle.md), `y² = x³ + 7` over F_n, is
nicknamed **Hal-512**.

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
| Embedding degree | `n − 1`, proven in Lean | `n − 1`, proven in Lean |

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

where P306 is a 306-bit prime. PARI/GP's `factor` returns this in a few
seconds.
The script `docs/raw/2026-12-05-p512-embedding.gp` proves each factor prime
with `isprime`, checks the product, and checks that `p` raised to
`(n − 1)/q` is not 1 modulo `n` for every prime factor `q`. Its output is
beside it. The same factorization drives the Lean proof described below. A
pairing would map the
curve into a field whose elements take more than 2⁵²⁰ bits to write down, so
the MOV and Frey-Rück reductions don't apply.

## What was checked

Three tools cover the parameters, the same three as for the main curve
([verification status](../verification/status.md)).

`k384 params` derives the order from the
[CM formulas](../concepts/cm-order-computation.md), confirms it with a point
of that order, and checks the GLV constants and the split bound with exact
integers.

`verify.gp` has a block for this curve. It runs the same `koblitzk` routine
as the 384-bit curves with the width set to 512: `isprime` on `p`, `n` and
the twist's 511-bit factor, the orders by `ellcard` and again by Hasse's
bound with random points, the generator, and the GLV constants. A second
block checks the embedding degree from the factorization above and checks
that `y² = x³ + 7` over F_n has `p` points. It was run on 2026-12-05 and
passes.

The one-off script `docs/raw/2026-12-05-p512-check.gp` also factors the
other five orders of `j = 0` curves over this field up to 10⁶. Every one has
a small factor, the same as at 384 bits, so an implementation has to
validate points.

## Lean proofs

The proofs are a second Lean library, `K512`, in the same Lake package as
the main curve's. `lean/K512/Curve.lean` proves the same statements as the
main curve's `Main.lean`, with no hypotheses:

| Theorem | Statement |
|---|---|
| `p_prime`, `n_prime` | `p` and `n` are prime |
| `generator_order` | `G = (2, Gy)` has order `n` |
| `group_order` | the curve has exactly `n` points |
| `cofactor_one` | the cofactor is 1 |
| `twist_group_order` | `y² = x³ − 7` has exactly `3·m` points, with `m = (2p + 2 − n)/3` |
| `embedding_degree` | the order of `p` modulo `n` is `n − 1` |

The route is the main curve's ([Lean proofs](../verification/lean-proofs.md))
with the two primes trading places. There, `p − 1` factored easily and
`n − 1` didn't, so `p` got the Lucas-Pratt certificate and `n` was proven
prime from a chain on the partner curve. Here `p − 1` has a 139-digit
composite factor that wasn't split, and `n − 1` is fully factored. So `n`
gets the Lucas-Pratt certificate, and `p` is proven prime by the
Goldwasser-Kilian criterion from the curve itself: the generator is killed
by the prime `n` modulo `p`, and `n` is far above `2√p + 1`. One chain does
two jobs, and no partner chain is needed.

`lean/K512/Glv.lean` proves `field_fold`, `cube_roots`, `lattice_det`,
`lattice_kernel`, `reconstruct` and `split_bounds` for this curve, with the
split bound at 2²⁵⁶. It is generated by
`go run ./cmd/k384 lean -k 512 -c 314258493 -b 7 -name Glv -ns K512.Glv`.

`lean/scripts/gen_k512.py` regenerates the certificate file and the two
chains. All fourteen theorems are in `lean/Audit.lean`, and on 2026-12-05
the audit showed only the standard axioms for them.

Not proven in Lean: that the twist's 511-bit factor `m` is prime, that the
partner curve over F_n has `p` points, and anything about the eight-limb
code. PARI/GP covers the first two, and differential tests the third.

## Implementation notes

These notes were written before the code. The
[eight-limb package](../implementation/secp512k1-package.md) then followed
them, and its page records what was built. The scalar reduction did come out
at four rounds, and the masked lookup now has AVX2 and AVX-512 versions, of
which only AVX2 has been run.

**Field limbs.** Eight saturated 64-bit limbs, the same layout as the main
curve's six ([field arithmetic](../implementation/field-arithmetic.md)).
512 is a multiple of 64, so no bit is wasted. The alternatives need more
word products: nine 57-bit limbs take 81 against 64, and ten 52-bit limbs
take 100. The 52-bit layout is the one AVX-512 IFMA is built for, so it
would be the thing to measure if a vector multiplier were ever tried. At 384
bits the vector multiplier lost to scalar code on arm64
([SIMD](../implementation/simd.md)).

**Multiplication and squaring.** The row-by-row product with two carry
chains per row carries over unchanged, with eight rows of eight. Squaring
takes 28 cross products and 8 diagonal squares, 36 word products against 64.
Karatsuba isn't expected to pay at eight limbs, but nobody has measured it.

**Reduction.** `2⁵¹² ≡ 314258493 (mod p)`, so a 1,024-bit product folds
with eight single-word multiplies and two carry chains. The constant has 29
bits, so the carry out of that fold is below 2³⁰ and folds with one more
multiply. The bound the main curve's `foldCarry` proof needs,
`(c + 1)·314258493 ≤ 2⁶⁴` for a carry `c`, holds with room to spare. Weak
reduction works the same way: results stay below 2⁵¹² and only comparison
and serialization normalize.

**Scalars.** Eight limbs, fully reduced. The complement `2⁵¹² − n` has 257
bits, so it takes five limbs, where the main curve's 193-bit complement
takes four ([scalar arithmetic](../implementation/scalar-arithmetic.md)).
Each fold round shrinks the value by 255 bits, a little under four limbs,
where the main curve's shrinks it by 191. How many rounds a 1,024-bit
product needs has not been worked out.

**GLV and the tables.** Split halves are below 2²⁵⁶, proven above, so each
half is four limbs. The reciprocal constants for the Go-style split would be
recomputed at a 768-bit shift, and the main curve's `SplitReciprocal` proof
would be redone for them. Table entries are 128 bytes per affine point. A
fixed-base table of 4-bit digits has 128 windows where the main curve has
96. The masked constant-time lookup is where Go's `simd` package won at 384
bits, on arm64 with two limbs per vector. A coordinate here is eight limbs,
which is one AVX-512 register, but the project has never measured AVX-512.

**Inversion.** Safegcd with nine signed 62-bit limbs, where the main curve
uses seven ([inversion](../implementation/inversion.md)). The Bernstein-Yang
bound `⌊(49d + 57)/17⌋` gives 1,479 divsteps for `d = 512`, which is 24
batches of 62 where the main curve has 18.

**Square roots and the generator.** `p ≡ 3 (mod 4)`, so a square root is
one exponentiation by `(p + 1)/4`. The generator is `x = 2`, not `x = 1`.

**Schnorr.** The main curve's scheme with every size scaled: SHA-512 for
the tagged hashes, 64-byte x-only keys and 128-byte signatures.

**Proofs.** The limb proofs are about a model extracted from the Go source
and refer to its bindings, so each of the nineteen would be redone at eight
limbs ([limb proofs](../verification/limb-proofs.md)). The parameter proofs
above don't depend on the implementation and would stand as they are.

## What it costs

Keys are 64 bytes x-only or 65 compressed, and signatures 128 bytes. A
verification takes about 103 µs on an M4 Max and 150 µs on an Intel
i9-13900K, which is 1.8 and 2.0 times the main curve's cost on the same
machines ([benchmarks](../implementation/benchmarks.md)). The estimate made
from operation counts before the code existed was 2.4 times.

## Other full-rule hits

Seven values of `c` below 10⁹ pass the whole rule: 314,258,493, 322,521,573,
427,918,449, 660,814,437, 694,609,125, 781,994,013 and 954,158,817.
