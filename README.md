# secp384k1

A 384-bit analogue of Bitcoin's secp256k1: the curve `y² = x³ + 7` over a
pseudo-Mersenne prime field, with prime group order, cofactor one, and the same
cheap endomorphism that libsecp256k1 uses for its GLV speedup.

SEC 2 never defined a `secp384k1`. At this width it only specifies secp384r1
(NIST P-384), which has no efficient endomorphism. This repo works out what the
Koblitz-style curve would be, checks the parameters in independent ways, and
ships a limb-based Go implementation with benchmarks. The name is a working
name, and the curve has had no outside review. Like every elliptic curve, it
falls to Shor's algorithm. The Go code is **not constant time**, so don't use
it for real keys.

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
hit is `c = 225,114,369`. The [curve page](docs/wiki/curves/secp384k1.md) has
the full parameter set, and [selection rules](docs/wiki/concepts/selection-rules.md)
covers the three other candidates we looked at:

| | **Main** | Smallest c | Twist-optimal, any b | Lean-certified |
|---|---:|---:|---:|---:|
| Field prime p | 2³⁸⁴ − 225,114,369 | 2³⁸⁴ − 464,289 | 2³⁸⁴ − 3,474,933 | 2³⁸⁴ − 2¹⁹² − 7,036,553 |
| b | 7 | 7 | 11 | 7 |
| Quadratic twist order | 3 × P383 | 9 × P381 | 3 × P383 | 160,329 × P367 |
| Group order proven in Lean | no | no | no | yes |
| GLV split bound proven in Lean | yes | yes | yes | no |

## Does it keep GLV and the libsecp256k1 tricks?

Yes. `p ≡ 1 (mod 3)`, so `(x, y) → (βx, y)` is multiplication by `λ`, and
every scalar splits into two halves below 2¹⁹² (proven in Lean for all
integers `k`). `p ≡ 3 (mod 4)` makes a square root one exponentiation. The
fold constant has 28 bits, so reduction modulo `p` is a one-word multiply.
`a = 0` gives the 2M + 5S doubling. Mixed addition, wNAF, Strauss
interleaving, the shared-z table and precomputed generator tables don't depend
on the prime at all.
[Which libsecp256k1 techniques carry over](docs/wiki/concepts/libsecp256k1-techniques.md)
goes through each one, what it needs, and whether this repo implements it.

## Layout

  * The root package is the optimized implementation: six saturated 64-bit
    limbs, Jacobian coordinates, GLV, and Strauss multiplication.
  * `curvesearch/` and `cmd/k384` are the `math/big` research tools: the prime
    search, parameter derivation, a verifier for every published constant,
    and a generator for the Lean GLV proofs.
  * `lean/` holds Lean 4 proofs: a full group-order proof for one candidate,
    and field-reduction + GLV proofs for the other three.
  * `docs/` is the knowledge base. Start with the
    [overview](docs/wiki/overview.md). [docs/index.md](docs/index.md) lists every
    page, `docs/wiki/` holds the pages, `docs/raw/` holds the sources they
    were built from (the original write-up and the search output), and
    [docs/log.md](docs/log.md) is the history. [AGENTS.md](AGENTS.md) says how
    the wiki is maintained.

## Speed

On an Apple M4 Max, pure Go, fastest of 15 runs on a loaded machine:

| Operation | Time |
|---|---:|
| Field multiplication | 27.1 ns |
| `ScalarBaseMult`, k·G | 30.8 µs |
| `ScalarMult`, k·P with GLV | 67.9 µs |
| k·P, same code without GLV | 108.7 µs |
| `DoubleScalarMult`, a·P + b·G | 79.1 µs |
| NIST P-384 k·P, Go standard library (constant time) | 236.9 µs |

The full table and the caveats are on the
[benchmarks page](docs/wiki/implementation/benchmarks.md).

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

# Lean proofs. The first command fetches prebuilt mathlib files.
cd lean
lake exe cache get Mathlib.AlgebraicGeometry.EllipticCurve.Affine.Point Mathlib.NumberTheory.LucasPrimality Mathlib.Tactic.ReduceModChar Mathlib.Tactic.NormNum.Prime Mathlib.Tactic.LinearCombination Mathlib.Tactic.Linarith
lake build
lake env lean Audit.lean
```

[Verification status](docs/wiki/verification/status.md) says which claim is
checked by which tool and what was actually run. `verify.gp`, the independent
PARI/GP point count, has not been run for this repo. What else is missing is
on the [open questions](docs/wiki/open-questions.md) page.

## Sources

- [SEC 2 curve parameters](https://www.secg.org/sec2-v2.pdf)
- [libsecp256k1 implementation overview](https://github.com/bitcoin-core/secp256k1#implementation-details), [scalar split and error bounds](https://github.com/bitcoin-core/secp256k1/blob/master/src/scalar_impl.h), [joint multiplication](https://github.com/bitcoin-core/secp256k1/blob/master/src/ecmult_impl.h), [fixed-generator multiplication](https://github.com/bitcoin-core/secp256k1/blob/master/src/ecmult_gen_impl.h)
- [BIP340 point decoding](https://bips.dev/340/), [SafeCurves on twists](https://safecurves.cr.yp.to/twist.html)
- The original exploration lives on the `docs/k384-curves` branch of `Roasbeef/btcd`. It's imported here as the first commit and kept verbatim in `docs/raw/`.
