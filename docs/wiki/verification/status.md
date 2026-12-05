---
title: Verification status
type: verification
updated: 2026-12-05
sources: [cmd/k384/main.go, secp384k1_test.go, lean/Audit.lean, verify.gp, docs/raw/2026-12-05-implementation-review.md]
---

# Verification status

Three tools check the project's claims: the Go tooling (`k384` and the
tests), the Lean 4 project, and a PARI/GP script. This page says which claim
rests on which.

## The matrix

| Claim | Go | Lean 4 + mathlib | PARI/GP |
|---|---|---|---|
| Main curve: p, n prime | probabilistic | no | no |
| Main curve: group order = n | CM + order-n point | no | no |
| Main curve: twist = 3 × P383 | checked | no | no |
| Main curve: field fold, β, λ, lattice, split below 2¹⁹² | checked | **proven** | no |
| Main curve: limb arithmetic matches `math/big` | differential tests | no | no |
| b = 11 curve: p, n prime, group order, twist | as for the main curve | no | no |
| b = 11 curve: field fold, β, λ, lattice, split below 2¹⁹² | checked | **proven** | no |
| Smallest-c: p, n prime | probabilistic | no | in script |
| Smallest-c: group order = n | CM + order-n point | no | in script (SEA) |
| Smallest-c: twist = 9 × P381 | checked | no | in script |
| Smallest-c: field fold, β, λ, lattice, split below 2¹⁹² | checked | **proven** | in script |
| Lean-certified: p, n prime | probabilistic | **proven** (Lucas-Pratt) | in script |
| Lean-certified: group order = n, cofactor 1 | CM + order-n point | **proven** | in script (SEA) |

The curve pages are [secp384k1](../curves/secp384k1.md),
[b = 11](../curves/twist-optimal-b11.md),
[smallest-c](../curves/smallest-c.md) and
[Lean-certified](../curves/lean-certified.md).

## What the entries mean

"Probabilistic" is `math/big`'s Baillie-PSW test plus 64 Miller-Rabin
rounds. No composite is known to pass Baillie-PSW, but it isn't a proof.

"CM + order-n point" is the argument on the
[CM page](../concepts/cm-order-computation.md): `n` is one of the six orders
the theory allows, `n` is prime, and a finite point is killed by `n`. Given
that `p` and `n` are prime, this part is exact.

"Checked" means `go run ./cmd/k384 verify` recomputes the value and compares
it, and exits non-zero on a mismatch. As of 2026-12-05 it passes all 26
checks.

"Proven" means a Lean theorem, covered by `lean/Audit.lean`. See
[Lean proofs](lean-proofs.md).

"In script" means `verify.gp` contains the check. **The script has not been
run for this repo**, because PARI/GP wasn't installed on the machine. It
came with the [original write-up](../sources/original-writeup.md), which
reports it passing. It would give an independent SEA point count for the two
older curves, and it doesn't cover the two newer ones yet.

## What was actually run on 2026-12-05

`go test ./...` passes. `go run ./cmd/k384 verify` passes. The full Lean
project builds on Lean 4.26.0 with mathlib v4.26.0 (1,900 jobs), and the
audit prints only `propext`, `Classical.choice` and `Quot.sound`, with no
`sorryAx`.

## The independent review

A separate reviewer went through the limb implementation and the README's
mathematical claims and found no correctness bug
([summary](../sources/implementation-review.md)). It reviewed the code when
it targeted the smallest-c prime. The move to the main curve changed the
constants, two addition-chain tails, and the scalar reduction, which gained
a fourth limb and a fourth round. Those changes pass the same differential
tests plus an exhaustive limb-pattern test, but have not had a second
reviewer.

## What none of this covers

The checks establish the arithmetic. They are not a cryptographic assessment
of the curve, and they say nothing about side channels, because the code
makes no attempt at constant time. See
[open questions](../open-questions.md).
