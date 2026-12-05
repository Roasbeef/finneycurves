---
title: Lean proofs
type: verification
updated: 2026-12-05
sources: [lean/K384.lean, lean/Audit.lean, lean/K384/Primes.lean, lean/K384/Multiple.lean, lean/K384/Group.lean, lean/K384/Preferred.lean, lean/K384/TwistOptimalB7.lean, lean/K384/TwistOptimal.lean, docs/raw/2026-12-04-k384-lean-readme.md, cmd/k384/lean.go]
---

# Lean proofs

The `lean/` directory is a Lean 4 project pinned to Lean 4.26.0 and mathlib
v4.26.0. It has two kinds of proof.

## The full proof, for one curve

For the [Lean-certified curve](../curves/lean-certified.md) the project
proves everything a set of domain parameters claims. The group in every
statement is mathlib's group of nonsingular affine points plus the point at
infinity.

| Theorem | Statement | File |
|---|---|---|
| `p_prime`, `n_prime` | both moduli are prime | `K384/Primes.lean` |
| `generator_mul` | `n·G = 0` | `K384/Multiple.lean` |
| `generator_order` | `G` has order exactly `n` | `K384.lean` |
| `group_order` | the group has exactly `n` elements | `K384.lean` |
| `cofactor_one` | the cofactor is 1 | `K384.lean` |

Primality uses Lucas-Pratt certificates: a witness of full multiplicative
order, the complete factorization of the predecessor, and a recursive proof
that each factor is prime.

The generator order uses a 2,000-line addition chain from `G` to `n·G`. Each
step supplies the slope of the line, so Lean only has to check a
multiplication identity instead of computing a modular inverse in the kernel.

The group order avoids Hasse's theorem. Each affine point is encoded by its
x-coordinate and one bit, so the group has at most `2p + 1` elements. It's a
positive multiple of `n` by Lagrange, and `2p + 1 < 2n` leaves only `n`.
That inequality needs `n > p`, which is why this proof exists for this curve
and not the others (the curve page explains the constraint).

## The GLV proofs, for three curves

For the [main curve](../curves/secp384k1.md), the
[smallest-c curve](../curves/smallest-c.md) and the
[b = 11 curve](../curves/twist-optimal-b11.md), the project proves the
integer facts that the fast arithmetic relies on:

| Theorem | Statement |
|---|---|
| `field_fold` | `lo + 2³⁸⁴·hi ≡ lo + c·hi (mod p)` |
| `cube_roots` | `β³ ≡ 1 (mod p)` and `λ³ ≡ 1 (mod n)`, neither equal to 1 |
| `lattice_det` | the basis determinant is `n` |
| `lattice_kernel` | both basis vectors satisfy `u + λv ≡ 0 (mod n)` |
| `reconstruct` | `k₁ + λ·k₂ ≡ k (mod n)` for every integer `k` |
| `split_bounds` | `|k₁| < 2¹⁹²` and `|k₂| < 2¹⁹²` for every integer `k` |

The files are `K384/TwistOptimalB7.lean` (main curve), `K384/Preferred.lean`
(smallest-c) and `K384/TwistOptimal.lean` (b = 11). The file names predate
the choice of main curve.

`split_bounds` is about exact nearest-integer rounding. The Go code rounds
through precomputed reciprocals, and the argument that the bound survives
that is in prose, not in Lean
([GLV](../concepts/glv-endomorphism.md)).

These proofs take `p`, `n`, `β` and `λ` as given integers. They don't prove
that `p` and `n` are prime, that `n` is the group order, or that `β` and `λ`
correspond on the curve. Those rest on the Go checks
([verification status](status.md)).

## Generated files

Two of the three GLV files are generated:

```sh
go run ./cmd/k384 lean -c 225114369 -b 7 -name TwistOptimalB7
go run ./cmd/k384 lean -c 3474933 -b 11 -name TwistOptimal
```

Run with `-c 464289 -b 7 -name Preferred`, the generator reproduces the
hand-written `Preferred.lean` exactly apart from its doc comment, which is
the evidence that the template is faithful.

## Running them

```sh
cd lean
lake exe cache get Mathlib.AlgebraicGeometry.EllipticCurve.Affine.Point Mathlib.NumberTheory.LucasPrimality Mathlib.Tactic.ReduceModChar Mathlib.Tactic.NormNum.Prime Mathlib.Tactic.LinearCombination Mathlib.Tactic.Linarith
lake build
lake env lean Audit.lean
```

The audit lists the axioms each theorem depends on. On 2026-12-05 all 24
lines showed only `propext`, `Classical.choice` and `Quot.sound`, or no
axioms at all.

## What a full proof for the main curve would take

Two things, both on the [open questions](../open-questions.md) list.
Primality certificates need the factorizations of `p − 1` and `n − 1`. And
the group order needs an argument that works when `n < p`. One candidate:
the curve and its quadratic twist together have exactly `2p + 2` points,
which is elementary, and a point of order `n` on the curve plus a point of
large prime order on the twist then pin both orders down without Hasse.
