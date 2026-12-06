---
title: Verification status
type: verification
updated: 2026-12-05
sources: [lean-goose/Audit.lean, docs/raw/2026-12-06-second-review.md, lean/K384/Limbs/Field.lean, lean/K384/Limbs/Scalar.lean, limbmodel_test.go, lean/K384/Main.lean, lean/K384/SplitReciprocal.lean, cmd/k384/main.go, secp384k1_test.go, lean/Audit.lean, verify.gp, docs/raw/2026-12-05-implementation-review.md, lean/K512/Curve.lean, lean/K512/Glv.lean]
---

# Verification status

Three tools check the project's claims: the Go tooling (`k384` and the
tests), the Lean 4 project, and a PARI/GP script. This page says which claim
rests on which.

## The matrix

| Claim | Go | Lean 4 + mathlib | PARI/GP |
|---|---|---|---|
| Main curve: p, n prime | probabilistic | **proven** | proven (`isprime`) |
| Main curve: group order = n, cofactor 1 | CM + order-n point | **proven** | CM count, and Hasse + random points |
| Main curve: twist order = 3·m | checked | **proven** | CM count, and Hasse + random points |
| Main curve: m is a 383-bit prime | probabilistic | no | proven (`isprime`) |
| Main curve: field fold, β, λ, lattice, split below 2¹⁹² | checked | **proven** | checked |
| Main curve: the split as the Go code computes it stays below 2¹⁹² | tested | **proven** | no |
| Main curve: embedding degree is n − 1 | checked, given the factors of n − 1 | **proven** | checked, given the factors of n − 1 |
| Main curve: field and scalar limb arithmetic (19 functions) returns the right residues | differential tests | **proven**, for a model extracted from the Go | no |
| Main curve: `foldCarry`, as Goose translates the Go source, computes what the extracted model says | differential tests | **proven** in `lean-goose/` | no |
| Main curve: the rest of the limb code matches `math/big` | differential tests | no | no |
| 512-bit candidate: p, n prime | probabilistic | **proven** | proven (`isprime`) |
| 512-bit candidate: group order = n, cofactor 1 | CM + order-n point | **proven** | CM count, and Hasse + random points |
| 512-bit candidate: twist order = 3·m | checked by `k384 params` | **proven** | CM count, and Hasse + random points |
| 512-bit candidate: m is a 511-bit prime | probabilistic | no | proven (`isprime`) |
| 512-bit candidate: field fold, β, λ, lattice, split below 2²⁵⁶ | checked by `k384 params` | **proven** | checked |
| 512-bit candidate: embedding degree is n − 1 | no, only above 100,000 | **proven** | checked, given the factors of n − 1 |
| 512-bit candidate: 2-cycle partner `y² = x³ + 7` over F_n has p points | checked by `k384 params` | no | Hasse + random points |
| 512-bit candidate: the eight-limb code matches `math/big` | differential tests | no | no |
| b = 11 curve: p, n prime, group order, twist | as the Go column above | no | as the PARI column above |
| b = 11 curve: field fold, β, λ, lattice, split below 2¹⁹² | checked | **proven** | checked |
| Smallest-c: p, n prime, group order, twist = 9 × P381 | as the Go column above | no | as the PARI column above |
| Smallest-c: field fold, β, λ, lattice, split below 2¹⁹² | checked | **proven** | checked |
| Lean-certified: p, n prime | probabilistic | **proven** (Lucas-Pratt) | proven (`isprime`) |
| Lean-certified: group order = n, cofactor 1 | CM + order-n point | **proven** | CM count, and Hasse + random points |

The curve pages are [secp384k1](../curves/secp384k1.md),
[b = 11](../curves/twist-optimal-b11.md),
[smallest-c](../curves/smallest-c.md),
[Lean-certified](../curves/lean-certified.md) and the
[512-bit candidate](../curves/secp512k1-candidate.md). `k384 verify` doesn't cover the 512-bit curve: its Go checks are the ones
`k384 params` runs, plus the tests of the
[eight-limb package](../implementation/secp512k1-package.md).

## What the entries mean

"Probabilistic" is `math/big`'s Baillie-PSW test plus 64 Miller-Rabin
rounds. No composite is known to pass Baillie-PSW, but it isn't a proof.

"CM + order-n point" is the argument on the
[CM page](../concepts/cm-order-computation.md): `n` is one of the six orders
the theory allows, `n` is prime, and a finite point is killed by `n`. Given
that `p` and `n` are prime, this part is exact.

"Checked" means `go run ./cmd/k384 verify` (Go column) or `verify.gp`
(PARI column) recomputes the value and compares it, and exits non-zero on a
mismatch.

"Proven" in the Lean column means a theorem covered by `lean/Audit.lean`.
See [Lean proofs](lean-proofs.md). "Proven, for a model extracted from the
Go" means the theorems are about Lean definitions that a Go program
generates from the source, and the step from source to definitions is tested
and not proven ([limb proofs](limb-proofs.md)). The `foldCarry` row is the one place where that step is proven, through Goose and Perennial, and its audit is `lean-goose/Audit.lean` ([the Goose and Perennial link](goose-link.md)). In the PARI column it means `isprime`,
which runs APR-CL or ECPP and returns a proven answer, though the proof
isn't written out as a certificate anyone else can check.

"CM count" is PARI's `ellcard`. For a curve with `j = 0` it uses the same
CM formula the Go tools do, so it is a second implementation of that
argument and not a different argument. The original write-up described this
as an SEA point count. It isn't one: `ellsea` on these curves returns in
under a millisecond.

"Hasse + random points" is the check in `verify.gp` that doesn't use CM.
Eight random points are killed by the claimed order `N`, at least one isn't
killed by `N/q` for the large prime `q` dividing `N`, and `N` is the only
multiple of `q` in the Hasse interval. So the group order is `N`.

## What was actually run on 2026-12-05

`go test ./...` passes, with and without `GOEXPERIMENT=simd`.
`go run ./cmd/k384 verify` passes all 27 checks. `gp -fq verify.gp`
(PARI/GP 2.19.1) passes for all five curves, both embedding degrees and the
512-bit partner. The Lean project builds on Lean 4.36.0 with mathlib v4.36.0
(6,471 jobs), and the audit's 76 lines show only `propext`, `Classical.choice` and
`Quot.sound`, with no `sorryAx`.

## The reviews

Two independent review passes have gone over the Go code, each by a
reviewer that had the code and none of the author's reasoning.

The [first](../sources/implementation-review.md), on 2026-12-05, covered the
original limb implementation and the README's mathematical claims, when the
code targeted the smallest-c prime. It found no correctness bug.

The [second](../sources/second-review.md), on 2026-12-06, covered what was
added afterwards: the two-chain multiplication and reduction, both safegcd
inverses, the complete-addition signing path, and the Schnorr scheme.

## What none of this covers

The checks establish the arithmetic. They are not a cryptographic assessment
of the curve. The signing path is written to be constant time, but nobody
has measured it. And the Schnorr scheme has no outside test vectors. See
[open questions](../open-questions.md).
