---
title: The eight-limb package (secp512k1)
type: implementation
updated: 2026-12-05
sources: [secp512k1/field.go, secp512k1/scalar.go, secp512k1/modinv.go, secp512k1/ecmult.go, secp512k1/schnorr.go, secp512k1/lookup_simd_amd64.go, secp512k1/lookup_simd_arm64.go, secp512k1/secp512k1_test.go, secp512k1/wnaf_test.go, secp512k1/lookup_simd_amd64_test.go, docs/raw/2026-12-05-bench-512]
---

# The eight-limb package (secp512k1)

`secp512k1/` implements the
[512-bit candidate](../curves/secp512k1-candidate.md), `y² = x³ + 7` over
`p = 2⁵¹² − 314,258,493`. It is the root package widened from six limbs to
eight, file for file, with the same API. This page lists what a plain
widening didn't cover. Everything else works the way the pages for the
384-bit code describe.

## What changed beyond the width

**Field.** Eight saturated limbs and 16-word products
([field arithmetic](field-arithmetic.md)). The fold constant has 29 bits
where the main curve's has 28, so the carry out of the first fold is below
2³⁰. `MulInt` accepts a smaller multiplier for the same reason: the largest
is `⌊2⁶⁴/314258493⌋`, a little under 2³⁶.

**Inverse and square root by exponentiation.** `p` has ones in bits 29 to
511, so both exponents start with a run of 483 ones. The chain builds runs
of 1, 2, 3, 6, 12, 15, 30, 60, 120, 240 and 480 and adds 3, for 482
squarings and 11 multiplications, then finishes with a 29-bit tail for
`p − 2` and a 27-bit tail for `(p + 1)/4`.

**Scalars.** The complement `D = 2⁵¹² − n` has 257 bits and takes five
limbs. `reduceWide` keeps the main curve's four rounds
([scalar arithmetic](scalar-arithmetic.md)):

| Round | Folds | Result is below |
|---|---|---|
| 1 | the top eight limbs | 2⁵¹²·(1 + D), thirteen limbs |
| 2 | the top five limbs | 2⁵¹² + D², so the ninth limb is at most 2 |
| 3 | the small ninth limb | may carry out once |
| 4 | that carry | below 2⁵¹² |

**Inversion.** Safegcd with nine signed 62-bit limbs and 24 constant-time
batches ([inversion](inversion.md)). The modulus constants are computed at
start-up, as in the root package, so none is typed in.

**GLV.** The split halves are four limbs. The reciprocal constants are
`round(2⁷⁶⁸·v/n)` for the two basis entries, and `mulShift768` rounds on bit
767. The wNAF length is 514 and the fixed-base table has 128 windows.

**Generator.** `x = 2`.

**Schnorr.** SHA-512 tagged hashes with tags `secp512k1/aux`, `/nonce` and
`/challenge`, 64-byte x-only keys and 128-byte signatures
([Schnorr](schnorr.md)). Like the main curve's scheme it is this repo's own
and has no outside test vectors.

**Table lookup.** The masked lookup has four builds: portable, NEON on
arm64, and AVX2 and AVX-512 on amd64, the last three behind
`GOEXPERIMENT=simd` ([SIMD](simd.md)). The amd64 build picks between its two
vector versions from the CPU's feature flags.

## How it's tested

The root package's tests were ported, and each arithmetic routine is checked
against `math/big` through `curvesearch`. Tests added for the new width:

| Test | What it checks |
|---|---|
| `TestScalarReduceWideExtremes` | `2¹⁰²⁴ − 1`, `(n − 1)²`, `n²`, and neighbours of multiples of `n` and `2⁵¹²` |
| `TestWideProducts` | `mul8`, `sqr8` and `reduce` on all 2¹⁶ patterns of all-zero and all-one limbs |
| `TestFoldWrap` | inputs built to force the second fold to wrap, which random inputs don't reach |
| `TestFieldExponents` | the two exponent tails, recomputed from `p` |
| `TestModInfo` | the safegcd modulus constants and the batch bound |
| `TestMulShift` | the 768-bit rounding shift against exact arithmetic |
| `TestBaseLookupMatchesGeneric` | the lookup a build selects against the portable one, every row and digit |
| `TestBaseLookupVectors` | on amd64 with `simd`, each vector lookup the CPU supports against the portable one; the log names the versions a run covered |
| `TestWnaf` | the recoding alone: digits sum to the scalar, are odd and in range, are at least `w` apart, and fit the buffer |

On 2026-12-05 `go test ./secp512k1/` passed on arm64 with and without
`GOEXPERIMENT=simd`, at 98.8% statement coverage, and the linux/amd64 test
binaries passed on an Intel i9-13900K, including the AVX2 lookup. The
AVX-512 lookup compiles and has not run on any machine.

## What it doesn't have

No Lean proofs of the limb code and no extracted model, unlike the root
package ([limb proofs](../verification/limb-proofs.md)). The constant-time
claim is by construction and unmeasured, as for the main curve. A fused
multiply-and-reduce and Karatsuba were not tried at eight limbs.

Timings are on the [benchmarks](benchmarks.md) page.
