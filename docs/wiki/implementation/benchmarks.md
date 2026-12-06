---
title: Benchmarks
type: implementation
updated: 2026-12-06
sources: [bench_test.go, modinv_test.go, schnorr_test.go, secp512k1/bench_test.go, secp512k1/lookup_test.go, docs/raw/2026-12-05-bench-512]
---

# Benchmarks

## Conditions

Apple M4 Max, Go 1.27.3, `darwin/arm64`, pure Go with no assembly, measured
on 2026-12-06. The machine was running other jobs at the time (load average
around 6 on 16 cores), so each figure is the fastest of 15 runs:

```sh
go test -run xxx -bench . -benchtime 200ms -count 15 .
GOEXPERIMENT=simd go test -run xxx -bench . -benchtime 200ms -count 15 .
```

Treat the numbers as rough. The "before" column is the same suite on
2026-12-05, under a heavier load (around 12), so part of every improvement
in the table is the quieter machine. The rows where the code changed moved
far more than the rows where it didn't, which is the evidence that the
changes are real: `math/big` and P-384, which nothing here touched, moved
by 3 to 6 percent.

## Results

| Operation | 2026-12-05 | 2026-12-06 |
|---|---:|---:|
| Field multiplication | 27.1 ns | 15.4 ns |
| Field squaring | 21.8 ns | 13.4 ns |
| Field addition | 5.4 ns | 4.9 ns |
| Field inversion, constant time | 9.5 µs (Fermat) | 3.0 µs (safegcd) |
| Field inversion, variable time | n/a | 1.6 µs |
| Field square root | 9.3 µs | 5.6 µs |
| Scalar multiplication mod n | 78.6 ns | 65.3 ns |
| Scalar inversion, constant time | 38.5 µs (Fermat) | 3.1 µs (safegcd) |
| Scalar inversion, variable time | n/a | 1.6 µs |
| GLV split of one scalar | 343 ns | 289 ns |
| Point doubling (Jacobian) | 202 ns | 115 ns |
| Mixed addition (Jacobian + affine) | 349 ns | 204 ns |
| Full addition (Jacobian + Jacobian) | 465 ns | 279 ns |
| `ScalarBaseMult`, k·G | 30.8 µs | 18.2 µs |
| `ScalarMult`, k·P with GLV | 67.9 µs | 38.8 µs |
| k·P, same code without GLV | 108.7 µs | 60.5 µs |
| `DoubleScalarMult`, a·P + b·G | 79.1 µs | 46.5 µs |

The Fermat inverses are still in the code for testing. In this run they
took 5.8 µs (field) and 33.1 µs (scalar).

## Signatures

| Operation | Default build | `GOEXPERIMENT=simd` |
|---|---:|---:|
| Schnorr sign | 28.8 µs | 24.3 µs |
| Schnorr verify, key already parsed | 48.6 µs | 49.0 µs |
| Parse a public key (one square root) | 5.8 µs | 5.8 µs |
| Constant-time k·G | 28.1 µs | 24.0 µs |
| Constant-time table lookup, one row | 56.0 ns | 14.6 ns |

Verification doesn't use the vector code, so its two figures differ only by
noise. See [SIMD](simd.md) for what the experiment covered.

## Baselines from the same run

| Baseline | Time |
|---|---:|
| Field multiplication with `math/big` | 214 ns |
| k·P with the `math/big` double-and-add in `curvesearch` | 1,225 µs |
| NIST P-384 k·P, Go standard library | 226.4 µs |
| NIST P-384 k·G, Go standard library | 69.9 µs |

## Reading them

**Where the speedup came from.** Nearly all of it is
[field multiplication](field-arithmetic.md): adding each row of the product
as two plain carry chains instead of multiply-accumulate steps. Everything
above the field inherits that. The point formulas were then adjusted to
spend multiplications instead of additions, safegcd replaced the Fermat
inverses ([inversion](inversion.md)), and verification stopped allocating.

**GLV.** The [endomorphism](../concepts/glv-endomorphism.md) makes `k·P`
about 1.6 times faster than the same code without it (38.8 µs against
60.5 µs). The "without" figure comes from `scalarMultPlain`, which uses the
same tables and formulas with one full-length wNAF.

**Verification.** `a·P + b·G` costs 46.5 µs, 8 µs more than a single `k·P`,
because the generator streams ride on the same doublings and their tables
are precomputed ([point multiplication](point-multiplication.md)). A
[Schnorr](schnorr.md) verification adds two hashes and one variable-time
inversion to that.

**Against P-384.** The standard library's P-384 takes 226 µs for `k·P`.
The like-for-like comparison is constant-time fixed-base multiplication,
since both are constant-time code: 28.1 µs here against 69.9 µs, with the
caveat that the standard library's code is audited and this isn't. The
variable-time `k·P` at 38.8 µs isn't comparable to P-384's 226 µs in the
same way, since constant-time code pays for that, but it shows the room an
endomorphism and a verification-only code path give.

**Against `math/big`.** The limb code is about 14 times faster on a field
multiplication and about 32 times faster on a whole scalar multiplication.

## The 512-bit package, on two machines

The [eight-limb package](secp512k1-package.md) was measured next to the
root package on 2026-12-05, on the same M4 Max and on an Intel Core
i9-13900K running Linux. The raw output is in
`docs/raw/2026-12-05-bench-512`.

The M4 Max was badly loaded for this run, with a load average near 27 on 16
cores. Its figures are the fastest of 12 runs, six from each of the default
and `simd` builds, for the rows where the two builds run the same code. They
are slower than the tables above for that reason, and the comparison to
trust on that machine is between its own two columns. The Intel machine was
quiet, with a load average of 2 to 4 on 32 threads, and its figures are the
fastest of 6. Its binaries were cross-compiled with Go 1.27.3.

| Operation | M4 384 | M4 512 | Intel 384 | Intel 512 |
|---|---:|---:|---:|---:|
| Field multiplication | 18.9 ns | 23.3 ns | 25.2 ns | 39.0 ns |
| Field squaring | 16.4 ns | 20.5 ns | 21.9 ns | 29.2 ns |
| Field addition | 6.1 ns | 6.4 ns | 5.8 ns | 6.8 ns |
| Field inversion, constant time | 3.7 µs | 4.9 µs | 4.4 µs | 6.4 µs |
| Field inversion, variable time | 1.7 µs | 2.5 µs | 2.4 µs | 3.6 µs |
| Field square root | 6.7 µs | 11.2 µs | 8.8 µs | 15.9 µs |
| Scalar multiplication mod n | 76.7 ns | 93.1 ns | 87.4 ns | 124.7 ns |
| Point doubling | 137 ns | 183 ns | 186 ns | 290 ns |
| Mixed addition | 244 ns | 317 ns | 312 ns | 483 ns |
| `ScalarBaseMult`, k·G | 21.4 µs | 37.4 µs | 27.5 µs | 57.2 µs |
| `ScalarMult`, k·P with GLV | 45.3 µs | 80.1 µs | 60.7 µs | 125.5 µs |
| k·P without GLV | 70.8 µs | 124.6 µs | 97.8 µs | 198.4 µs |
| `DoubleScalarMult`, a·P + b·G | 50.8 µs | 94.2 µs | 72.6 µs | 147.2 µs |
| Schnorr verify, key already parsed | 57.4 µs | 102.9 µs | 76.1 µs | 149.9 µs |
| Parse a public key | 6.8 µs | 11.6 µs | 8.9 µs | 16.1 µs |

The signing path, where the vector lookup matters:

| Operation | Portable | Vector |
|---|---:|---:|
| Intel, 512: table lookup, one row | 105 ns | 25.0 ns (AVX2) |
| Intel, 512: constant-time k·G | 87.9 µs | 77.3 µs (AVX2) |
| Intel, 512: Schnorr sign | 90.0 µs | 79.5 µs (AVX2) |
| Intel, 384: Schnorr sign | 46.5 µs | not built |
| M4, 512: table lookup, one row | 60.8 ns | 36.6 ns (NEON) |
| M4, 512: constant-time k·G | 69.7 µs | 59.5 µs (NEON) |
| M4, 512: Schnorr sign | 64.3 µs | 59.1 µs (NEON) |

The M4 rows of this second table compare two separate runs on a loaded
machine and are the least reliable figures on the page. The root package
has no amd64 vector lookup.

**512 against 384.** A whole `k·P` or a verification costs about 1.8 times
as much on the M4 and about 2.0 times as much on the Intel machine. The
estimate made before the code existed was 2.4 times, from operation counts.
Field multiplication grows by less than the 64-to-36 ratio of word products
on the M4 (1.2 times) and by about that ratio on Intel (1.5 times).

**Intel against the M4.** Field multiplication at eight limbs is where the
two differ most, 39.0 ns against 23.3 ns. The product needs more live words
than x86-64 has registers, and a multiplication there costs a third more
than a squaring, where on the M4 the two are close. Nobody has tried an
x86-specific multiplier.

**Against P-521.** The standard library's P-521, the nearest curve it has,
took 636 µs for `k·P` and 184 µs for `k·G` on the M4, and 912 µs and 256 µs
on the Intel machine. The same caveats apply as for P-384 above.

## History

The suite on the [smallest-c curve](../curves/smallest-c.md), before the
move to the current prime, gave 71.4 µs for `k·P` with GLV and 79.9 µs for
`a·P + b·G`. The move changed neither beyond noise, which fits the
expectation that the size of the fold constant doesn't matter. The
2026-12-05 column above is the first run on the current prime.
