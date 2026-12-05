---
title: Benchmarks
type: implementation
updated: 2026-12-05
sources: [bench_test.go]
---

# Benchmarks

## Conditions

Apple M4 Max, Go 1.27.3, `darwin/arm64`, pure Go with no assembly, measured
on 2026-12-05 at commit `221c036`. The machine was running other jobs at the
time (load average around 12 on 16 cores), so each figure is the fastest of
15 runs:

```sh
go test -run xxx -bench . -benchtime 200ms -count 15 .
```

Treat the numbers as rough. A quiet machine should do a little better.

## Results

| Operation | Time |
|---|---:|
| Field multiplication | 27.1 ns |
| Field squaring | 21.8 ns |
| Field addition | 5.4 ns |
| Field inversion (Fermat) | 9.5 µs |
| Field square root | 9.3 µs |
| Scalar multiplication mod n | 78.6 ns |
| Scalar inversion mod n | 38.5 µs |
| GLV split of one scalar | 343 ns |
| Point doubling (Jacobian) | 202 ns |
| Mixed addition (Jacobian + affine) | 349 ns |
| Full addition (Jacobian + Jacobian) | 465 ns |
| `ScalarBaseMult`, k·G | 30.8 µs |
| `ScalarMult`, k·P with GLV | 67.9 µs |
| k·P, same code without GLV | 108.7 µs |
| `DoubleScalarMult`, a·P + b·G | 79.1 µs |

## Baselines from the same run

| Baseline | Time |
|---|---:|
| Field multiplication with `math/big` | 227 ns |
| k·P with the `math/big` double-and-add in `curvesearch` | 1,304 µs |
| NIST P-384 k·P, Go standard library | 236.9 µs |
| NIST P-384 k·G, Go standard library | 72.6 µs |

## Reading them

The [endomorphism](../concepts/glv-endomorphism.md) makes `k·P` about 1.6
times faster than the same code without it (67.9 µs against 108.7 µs). The
"without" figure comes from `scalarMultPlain`, which uses the same tables
and formulas with one full-length wNAF.

A verification-shaped `a·P + b·G` costs 79.1 µs, only 11 µs more than a
single `k·P`, because the generator streams ride on the same doublings and
their tables are precomputed
([point multiplication](point-multiplication.md)).

The limb code is about 8 times faster than `math/big` on a field
multiplication and about 19 times faster on a whole scalar multiplication.

The P-384 rows are not a like-for-like comparison. The standard library's
P-384 is constant time and this package isn't, and constant-time code pays
for that. They're there to show the ballpark for a 384-bit curve that has no
endomorphism.

## History

The same suite on the [smallest-c curve](../curves/smallest-c.md), before
the move to the current prime, gave 71.4 µs for `k·P` with GLV and 79.9 µs
for `a·P + b·G` under a heavier load. The differences are within the noise
of a busy machine, which fits the expectation that the size of the fold
constant doesn't matter.
