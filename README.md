# finneycurves

A 384-bit analogue of Bitcoin's secp256k1: the curve `y² = x³ + 7` over a
pseudo-Mersenne prime field, with prime group order, cofactor one, and the same
cheap endomorphism that libsecp256k1 uses for its GLV speedup.

SEC 2 never defined a `secp384k1`. At this width it only specifies secp384r1
(NIST P-384), which has no efficient endomorphism. This repo works out what the
Koblitz-style curve would be, checks the parameters in independent ways, and
ships a limb-based Go implementation with benchmarks. The name is a working
name, and the curve has had no outside review. Like every elliptic curve, it
falls to Shor's algorithm. The signing path is written to be constant time,
but nobody has measured it, and the Schnorr scheme here is not a standard.
Don't use it for real keys.

The family's nickname is **Finney**: this curve is **Finney-384** and the
512-bit candidate is **Finney-512**. The name is for Hal Finney, who in
February 2011 proposed using secp256k1's endomorphism to speed up signature
verification in Bitcoin
([Speeding up signature verification](https://bitcointalk.org/index.php?topic=3238.0)).
Both curves were chosen to keep that endomorphism. Each curve's 2-cycle
partner takes Hal Finney's first name, so the pairs are Finney-384 with
**Hal-384** and Finney-512 with **Hal-512**: Finney carries the keys and
signatures, and Hal exists for proofs about Finney. Nothing in the repo
implements the Hal curves yet. `secp384k1` and `secp512k1` remain the systematic names and the package names. The repo and
Go module are named `finneycurves` (`github.com/roasbeef/finneycurves`); until
2026-12-06 they were `secp384k1`. Neither is a
SECG curve, despite the `sec` prefix.

## The curve

```text
p      = 2^384 - 225114369
       = 0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff29506ff
n      = 0xfffffffffffffffffffffffffffffffffffffffffffffffe267ad6b9071c17330362ea374cbd1d5136432c91592e0c71
b      = 7
Gx     = 0x1
Gy     = 0x74ca6fba6612e219b7e2e1100ca93b9ca808c90a692df81d671c842fceeaed9422614bee9aece32569bd9f8e6eef0065
beta   = 0x7096eccefa2057c85292100cf31e330d82ba2e5a7fa3ed0d44a178f27282f01b4b1ac1a17616e57647a1cf30efa78cfc
lambda = 0x1ed8c9e3ee45b84875020eea10bab47a8688231ff136628392fcfbfe630b58519d3a4d5bd879c1d4c5c7f45bb95b0608
```

The selection rule has no tunable number in it. Search `p = 2³⁸⁴ − c` in
increasing order of `c`, and require `p` prime, `p ≡ 7 (mod 12)`,
`y² = x³ + 7` to have a 384-bit prime order, and the quadratic twist to have
order 3 times a prime, which is the best any such curve can reach. The first
hit is `c = 225,114,369`. Its embedding degree is `n − 1`, the largest
possible. The [curve page](docs/wiki/curves/secp384k1.md) has
the full parameter set, and [selection rules](docs/wiki/concepts/selection-rules.md)
covers the three other candidates we looked at:

| | **Main** | Smallest c | Twist-optimal, any b | Lean-certified |
|---|---:|---:|---:|---:|
| Field prime p | 2³⁸⁴ − 225,114,369 | 2³⁸⁴ − 464,289 | 2³⁸⁴ − 3,474,933 | 2³⁸⁴ − 2¹⁹² − 7,036,553 |
| b | 7 | 7 | 11 | 7 |
| Quadratic twist order | 3 × P383 | 9 × P381 | 3 × P383 | 160,329 × P367 |
| Group order proven in Lean | yes | no | no | yes |
| GLV split bound proven in Lean | yes | yes | yes | no |
| Field and scalar limb arithmetic proven in Lean, for a model extracted from the Go | yes | no | no | no |

## Does it keep GLV and the libsecp256k1 tricks?

Yes. `p ≡ 1 (mod 3)`, so `(x, y) → (βx, y)` is multiplication by `λ`, and
every scalar splits into two halves below 2¹⁹² (proven in Lean, including
for the reciprocal rounding the Go code uses). `p ≡ 3 (mod 4)` makes a square root one exponentiation. The
fold constant has 28 bits, so reduction modulo `p` is a one-word multiply.
`a = 0` gives the 2M + 5S doubling. Mixed addition, wNAF, Strauss
interleaving, the shared-z table and precomputed generator tables don't depend
on the prime at all.
[Which libsecp256k1 techniques carry over](docs/wiki/concepts/libsecp256k1-techniques.md)
goes through each one, what it needs, and whether this repo implements it.

## Key and signature sizes

The Schnorr scheme is BIP340 moved to this curve, with SHA-384 in place of
SHA-256. Every field element and scalar takes 48 bytes, so each object is one
and a half times the size of its secp256k1 counterpart:

| Object | secp384k1 | BIP340 on secp256k1 |
|---|---:|---:|
| Private key | 48 bytes | 32 bytes |
| Public key (x-only) | 48 bytes | 32 bytes |
| Signature (R.x followed by s) | 96 bytes | 64 bytes |

The [Schnorr page](docs/wiki/implementation/schnorr.md) has the details.

## Layout

  * The root package is the optimized implementation: six saturated 64-bit
    limbs, Jacobian coordinates, GLV, Strauss multiplication, safegcd
    inversion, and BIP340-style Schnorr signatures.
  * `curvesearch/` and `cmd/k384` are the `math/big` research tools: the prime
    search, parameter derivation, a verifier for every published constant,
    and a generator for the Lean GLV proofs.
  * `limbmodel/` extracts the straight-line limb code of `field.go` and
    `scalar.go` into Lean definitions.
  * `lean/` holds Lean 4 proofs: that the main curve has exactly `n` points
    with `p` and `n` prime, that its embedding degree is `n − 1`, that the
    GLV split the Go code computes stays below 2¹⁹², that the extracted
    field and scalar limb code returns the right residues
    ([limb proofs](docs/wiki/verification/limb-proofs.md)), a full
    group-order proof for the first candidate, field-reduction + GLV
    proofs for the other two, and the group order, embedding degree and GLV
    proofs for a
    [512-bit candidate](docs/wiki/curves/secp512k1-candidate.md).
  * `secp512k1/` is the root package widened to eight limbs for that
    candidate, `y² = x³ + 7` over `p = 2⁵¹² − 314,258,493`, with the same
    API and tests
    ([notes](docs/wiki/implementation/secp512k1-package.md)).
  * `lean-goose/` is a second Lean package that links the Go source to those
    proofs through [Goose and Perennial](docs/wiki/verification/goose-link.md).
    It holds Goose's translation of `field.go` and a proof that the
    translated `foldCarry` computes what the extracted model says.
  * `docs/` is the knowledge base. Start with the
    [overview](docs/wiki/overview.md). [docs/index.md](docs/index.md) lists every
    page, `docs/wiki/` holds the pages, `docs/raw/` holds the sources they
    were built from (the original write-up and the search output), and
    [docs/log.md](docs/log.md) is the history. [AGENTS.md](AGENTS.md) says how
    the wiki is maintained.

## Speed

On an Apple M4 Max, pure Go, fastest of 15 runs with other jobs running:

| Operation | Time |
|---|---:|
| Field multiplication | 15.4 ns |
| `ScalarMult`, k·P with GLV | 38.8 µs |
| k·P, same code without GLV | 60.5 µs |
| `DoubleScalarMult`, a·P + b·G | 46.5 µs |
| Schnorr verify | 48.6 µs |
| Schnorr sign | 28.8 µs (24.3 µs with `GOEXPERIMENT=simd`) |
| NIST P-384 k·P, Go standard library (constant time) | 226.4 µs |

The full table and the caveats are on the
[benchmarks page](docs/wiki/implementation/benchmarks.md). Go's experimental
`simd` package helps the constant-time table lookup and loses badly on field
multiplication ([SIMD](docs/wiki/implementation/simd.md)).

## Reproducing

```sh
# Check the published group orders, twists and GLV constants.
go run ./cmd/k384 verify

# Full parameters for one candidate.
go run ./cmd/k384 params -c 225114369 -b 7

# Re-run part of the search.
go run ./cmd/k384 search -to 1000000

# Tests and benchmarks for the limb implementation.
go test ./...
go test -run xxx -bench . .

# Regenerate the Lean model of the limb code. A test fails if it is stale.
go run ./cmd/k384 limbs > lean/K384/Limbs/Gen.lean

# Lean proofs. The first command fetches prebuilt mathlib files.
cd lean
lake exe cache get Mathlib.AlgebraicGeometry.EllipticCurve.Affine.Point Mathlib.NumberTheory.LucasPrimality Mathlib.Tactic.ReduceModChar Mathlib.Tactic.NormNum.Prime Mathlib.Tactic.LinearCombination Mathlib.Tactic.Linarith Mathlib.NumberTheory.LegendreSymbol.QuadraticChar.Basic Mathlib.NumberTheory.LegendreSymbol.ZModChar Mathlib.Tactic
lake build
lake env lean Audit.lean
cd ..

# The Goose and Perennial link. This builds Perennial from source.
cd lean-goose
lake exe cache get
lake build
lake env lean Audit.lean
cd ..

# PARI/GP cross-check of every curve's primes, orders and GLV constants.
gp -fq verify.gp
```

[Verification status](docs/wiki/verification/status.md) says which claim is
checked by which tool and what was actually run. What's missing is on the
[open questions](docs/wiki/open-questions.md) page.

## Sources

- [SEC 2 curve parameters](https://www.secg.org/sec2-v2.pdf)
- [libsecp256k1 implementation overview](https://github.com/bitcoin-core/secp256k1#implementation-details), [scalar split and error bounds](https://github.com/bitcoin-core/secp256k1/blob/master/src/scalar_impl.h), [joint multiplication](https://github.com/bitcoin-core/secp256k1/blob/master/src/ecmult_impl.h), [fixed-generator multiplication](https://github.com/bitcoin-core/secp256k1/blob/master/src/ecmult_gen_impl.h)
- [BIP340 point decoding](https://bips.dev/340/), [SafeCurves on twists](https://safecurves.cr.yp.to/twist.html)
- The original exploration lives on the `docs/k384-curves` branch of `Roasbeef/btcd`. It's imported here as the first commit and kept verbatim in `docs/raw/`.
