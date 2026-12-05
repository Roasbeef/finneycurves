---
title: Open questions
type: questions
updated: 2026-12-05
sources: [docs/raw/2026-12-05-implementation-review.md, verify.gp]
---

# Open questions

What hasn't been done, roughly in order of how much it would add.

## Verification gaps

**Run `verify.gp`, and extend it.** The PARI/GP script gives an SEA point
count that's independent of the CM argument. It has not been run for this
repo, and it only covers the [smallest-c](curves/smallest-c.md) and
[Lean-certified](curves/lean-certified.md) curves. It needs the
[main curve](curves/secp384k1.md) added. Details on
[verification status](verification/status.md).

**A second review of the scalar reduction.** The four-round `reduceWide`
was written after the [independent review](sources/implementation-review.md).
It passes an exhaustive limb-pattern test, but nobody else has derived its
bounds. See [scalar arithmetic](implementation/scalar-arithmetic.md).

**Primality certificates for the main curve.** Lucas-Pratt certificates
need the complete factorizations of `p − 1` and `n − 1`, two 384-bit
numbers. Nobody has tried to factor them yet. A Pocklington-style
certificate needs only a partial factorization, but mathlib has the Lucas
test and not that one.

**A Lean proof of the main curve's group order.** The existing proof needs
`n > p`. An approach that doesn't: show that the curve and its quadratic
twist have `2p + 2` points between them, then use a point of order `n` on
one and a point of order `(2p + 2 − n)/3` on the other. See
[Lean proofs](verification/lean-proofs.md).

**A Lean proof of the reciprocal split bound.** The exact-rounding bound is
proven. The version the Go code uses is argued in a comment. See
[GLV](concepts/glv-endomorphism.md).

## Implementation gaps

**Constant time.** Nothing in the package is. A signing path needs complete
addition formulas or a careful comb, constant-time table lookups, and
scalar blinding. See
[point multiplication](implementation/point-multiplication.md).

**safegcd.** Field inversion takes 9.5 µs and scalar inversion 38 µs, both
by exponentiation. A port of libsecp256k1's `modinv64` with bounds for
384-bit inputs would cut both several-fold.

**A signature scheme.** There's no ECDSA or BIP340-style Schnorr on top.
`LiftX` and `DoubleScalarMult` are the pieces a verifier needs.

**Lazy limbs.** The choice of 6×64 saturated limbs over a 7×56 lazy layout
is argued from operation counts and not measured. A C port would likely
want the lazy layout and would need its magnitude bounds derived. See
[field arithmetic](implementation/field-arithmetic.md).

**Benchmarks on a quiet machine.** The published numbers were taken under
load. See [benchmarks](implementation/benchmarks.md).

## Questions about the curve

**Outside review.** The arithmetic is checked. The curve has had no
cryptographic assessment by anyone outside the project. CM discriminant −3
is the same structural property secp256k1 has, with the same known
trade-offs.

**Is `p ≡ 3 (mod 4)` worth 180 million in c?** Allowing `p ≡ 1 (mod 4)`
gives a `b = 7` twist-optimal curve at `c = 42,367,239`. The project judged
cheap square roots worth more than a smaller constant
([selection rules](concepts/selection-rules.md)), and the constant's size
has no measured cost.

**Why doesn't the first-hit rule reproduce secp160k1?** See
[SECG selection rule](concepts/secg-selection-rule.md).

**Embedding degree.** The tools check that it exceeds 100,000. The exact
value needs the factorization of `n − 1`.
