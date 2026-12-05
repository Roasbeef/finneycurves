---
title: Which libsecp256k1 techniques carry over
type: concept
updated: 2026-12-05
sources: [field.go, scalar.go, group.go, ecmult.go, docs/raw/2026-12-04-k384-writeup.md]
---

# Which libsecp256k1 techniques carry over

The question this page answers: does the [main curve](../curves/secp384k1.md)
still allow GLV and the other techniques libsecp256k1 relies on? Yes. Each of
them depends on a property of the curve, and the main curve has all of those
properties. Moving from `c = 464,289` to `c = 225,114,369` changed none of
them.

## What each technique needs

| Technique | Needs | Main curve | In this repo |
|---|---|---|---|
| GLV endomorphism split | `p ≡ 1 (mod 3)`, prime order | yes, halves below 2¹⁹² | implemented, split bound proven in Lean |
| One-word field reduction | `p = 2ᵏ − c` with `c` below one word | yes, `c` has 28 bits | implemented |
| `a = 0` doubling | curve coefficient `a = 0` | yes | implemented, 2M + 5S |
| Jacobian mixed addition | nothing special | yes | implemented, 7M + 4S |
| Effective-affine table (shared z) | `a = 0`, so formulas ignore `b` | yes | implemented |
| wNAF + Strauss interleaving | odd prime order | yes | implemented, four streams |
| Precomputed generator tables | a fixed `G` | yes | implemented, width 13 plus a 4-bit fixed-base table |
| Square root by one exponentiation | `p ≡ 3 (mod 4)` | yes | implemented, exponent `(p + 1)/4` |
| X-only keys, BIP340-style lift | cheap square root, cofactor 1 | yes | `LiftX` exists, no signature scheme yet |
| Scalar reduction by the complement of `n` | `2ᵏ − n` about half width | yes, 193 bits | implemented, four-limb constant |
| safegcd modular inverse | nothing special | applies | not implemented, inversion is Fermat |
| Constant-time comb with blinding | a fixed `G` | applies | not implemented |
| Pippenger multi-scalar multiplication | nothing special | applies | not implemented |
| Batch verification | Schnorr-style equation | applies | not implemented |
| 2-cycle partner curve | prime `p` and `n` | yes, `y² = x³ + 5` over F_n | found, not implemented |

## What changes compared with secp256k1

Nothing structural, but four details do.

The limb layout. libsecp256k1 uses 5×52 (or 10×26) limbs so it can put off
carries in portable C. This repo uses 6×64 saturated limbs, because Go can
reach the carry flag. See
[field arithmetic](../implementation/field-arithmetic.md).

The fold constant. secp256k1 folds with `2³² + 977`, a 33-bit value. Here
it's `225114369`, a 28-bit value, so the fold is if anything simpler.

The scalar complement. `2²⁵⁶ − n` has 129 bits for secp256k1, one more than
half. Here `2³⁸⁴ − n` has 193 bits, also one more than half, so it needs a
fourth limb and one extra short folding round. See
[scalar arithmetic](../implementation/scalar-arithmetic.md).

The split constants. libsecp256k1's `g1` and `g2` use a 384-bit shift. Here
the shift is 576 bits and the multipliers take seven limbs. See
[the GLV page](glv-endomorphism.md).

## What hasn't been re-derived

The overflow bounds for a lazy 7×56 or 8×48 limb schedule, if someone wants
one for a C port. The constant-time signing path, including the comb
recoding and blinding offsets. The safegcd iteration counts for 384-bit
inputs. Window sizes tuned for cache behavior at 48-byte coordinates. These
are all on the [open questions](../open-questions.md) list.

## The same question for the other candidates

The [smallest-c](../curves/smallest-c.md) and
[b = 11](../curves/twist-optimal-b11.md) curves have every property in the
table too. The [Lean-certified curve](../curves/lean-certified.md) has GLV
and `p ≡ 3 (mod 4)`, but its prime needs a two-term reduction, so the
one-word fold doesn't apply.
