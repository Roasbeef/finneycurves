# secp384k1

A 384-bit analogue of Bitcoin's secp256k1: the curve `y² = x³ + 7` over a
pseudo-Mersenne prime field, with prime group order, cofactor one, and the same
cheap endomorphism that libsecp256k1 uses for its GLV speedup.

SEC 2 never defined a `secp384k1`. At this width it only specifies secp384r1
(NIST P-384), which has no efficient endomorphism. This repo works out what the
Koblitz-style curve would be, checks the parameters in independent ways, and
ships a limb-based Go implementation with benchmarks. The name is a working
name, and the curve has had no outside review. Like every elliptic curve, it
falls to Shor's algorithm.

The repo has four parts:

  * `README.md` (this file) records the parameters, the search that produced
    them, and what has been verified and how.
  * `curvesearch/` and `cmd/k384` are the `math/big` research tools: the prime
    search, parameter derivation, and a verifier for the published group
    orders, twists and GLV constants.
  * The root package is the optimized implementation of the main curve.
  * `lean/` holds Lean 4 proofs: a full group-order proof for one candidate,
    and field-reduction + GLV proofs for the other three.

## The candidates

We ended up with four curves, each first under a different rule. All four
have a 384-bit prime group order with cofactor one, and all four admit GLV.

| | **Main: twist-optimal, b = 7** | Smallest c, b = 7 | Twist-optimal, any b | Lean-certified |
|---|---:|---:|---:|---:|
| Field prime p | 2³⁸⁴ − 225,114,369 | 2³⁸⁴ − 464,289 | 2³⁸⁴ − 3,474,933 | 2³⁸⁴ − 2¹⁹² − 7,036,553 |
| Curve constant b | 7 | 7 | 11 | 7 |
| Generator x | 1 | 1 | 2 | 1 |
| p mod 4 | 3 | 3 | 3 | 3 |
| Group order n | prime, n < p | prime, n < p | prime, n < p | prime, p < n < 2³⁸⁴ |
| Quadratic twist order | 3 × P383 | 9 × P381 | 3 × P383 | 160,329 × P367 |
| Field fold constant | 28 bits | 19 bits | 22 bits | needs two terms |
| Group order proven in Lean | no | no | no | yes |
| GLV split bound proven in Lean | yes | yes | yes | no |

`P383` means a 383-bit prime. The first column is the curve the Go package
implements, and the one we mean by secp384k1 from here on. The second column
was the preferred candidate in the original write-up, until the wider search
turned up the first.

**Main curve: p = 2³⁸⁴ − 225,114,369, b = 7.** Search `p = 2³⁸⁴ − c` in
increasing order of `c`. Require `p` prime, `p ≡ 7 (mod 12)`, the curve
`y² = x³ + 7` to have a 384-bit prime order, and the quadratic twist to have
the best order any of these curves can reach, which is 3 times a prime (see
below). The first hit is `c = 225,114,369`. The curve keeps Bitcoin's exact
equation and its `G = (1, √8)` style of generator, square roots are a single
exponentiation, and the selection rule has no tunable number in it. The fold
constant has 28 bits, which fits a single word with room to spare, so field
arithmetic costs the same as it would with a smaller constant.

**Smallest c with b = 7: p = 2³⁸⁴ − 464,289.** The same search with a looser
twist requirement, a prime times a cofactor of at most 9, stops much earlier,
at `c = 464,289`. Before it, `c = 170,937` and `c = 308,133` pass everything
except the twist test. This was the original preferred candidate. Its fold
constant is 19 bits and `2³⁸⁴ − n` has 191 bits (193 for the main curve), but
neither changes the cost of anything measurably, and the cutoff of 9 is a
judgment call that the main curve's rule doesn't need.

**Twist-optimal with any b: p = 2³⁸⁴ − 3,474,933, b = 11.** Keep the optimal
twist but drop the requirement that `b = 7`, taking the smallest `b` that
gives a prime order instead. The first hit comes much earlier, at
`c = 3,474,933` with `b = 11`. The cost is that the equation no longer
matches Bitcoin's.

**Lean-certified: p = 2³⁸⁴ − 2¹⁹² − 7,036,553, b = 7.** This was the first
candidate, picked so that a short machine-checked proof of the group order
exists. Its field reduction is slower and its twist is weaker, so it stays
around as the fully proven reference point, not as something to implement.

### Main curve parameters

```text
p      = 0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff29506ff
n      = 0xfffffffffffffffffffffffffffffffffffffffffffffffe267ad6b9071c17330362ea374cbd1d5136432c91592e0c71
b      = 7
Gx     = 0x1
Gy     = 0x74ca6fba6612e219b7e2e1100ca93b9ca808c90a692df81d671c842fceeaed9422614bee9aece32569bd9f8e6eef0065
beta   = 0x7096eccefa2057c85292100cf31e330d82ba2e5a7fa3ed0d44a178f27282f01b4b1ac1a17616e57647a1cf30efa78cfc
lambda = 0x1ed8c9e3ee45b84875020eea10bab47a8688231ff136628392fcfbfe630b58519d3a4d5bd879c1d4c5c7f45bb95b0608
```

`beta` is a field element modulo `p`, and `lambda` is a scalar modulo `n`. The
map `(x, y) → (beta·x, y)` equals multiplication by `lambda`.

### Smallest-c parameters (p = 2³⁸⁴ − 464,289)

```text
p      = 0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8ea5f
n      = 0xffffffffffffffffffffffffffffffffffffffffffffffffb9507b9c95e5c43bdca695014908513bac3f5f316d7b5103
b      = 7
Gx     = 0x1
Gy     = 0x780cf10c3a57e27b19da8946b2457d4df492b8adddb4b85bbc107f79a0a868aecaaef47fbf9ccd47978f91edfaff17f5
beta   = 0x114bc6c1ab890315fab6e837fe1ec8a83f710d4d0a65dfb956f78f76e045481fc8fa88ce1d17ada6c968b2e31433f4e7
lambda = 0x1b6be8e4d61f4a7aa9344b2feb94c649a703326b78a7d6a79548a9be408d99259c8ad2e47e3db7e2018eedfd8bb9ffc7
```

### Twist-optimal parameters, b = 11 (p = 2³⁸⁴ − 3,474,933)

```text
p      = 0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffcafa0b
n      = 0xffffffffffffffffffffffffffffffffffffffffffffffff543c2d2ad7e2c5dbde01406eb73896c9be6b508b0374d0d1
b      = 11
Gx     = 0x2
Gy     = 0x0d0594a7eed5eb0fa12555a7c12b417f413b2d0aaba08921f094f1cf020fe72993b925e8c389a0ac4ae9af7910b3ef35
beta   = 0xbdcba31d08f6fd7db454777840de584a90d4765c582466b089657045158a68836035253c00793b7b152627fd85955961
lambda = 0x58ba1cbece1eab723d3c6ebc6f0bb834e2e06fea780246e15aebe82947ffacab6909a977292332e83b36362c23836897
```

`k384 params -c <c> -b <b>` prints the full set for any candidate, including
the lattice basis.

## What the search found

The original search counted points on each candidate with SEA. We replaced
that with the CM structure of the curve, which is exact and far cheaper. Every
curve `y² = x³ + b` has complex multiplication by the Eisenstein integers. For
a prime `p ≡ 1 (mod 3)`, write `p = x² + 3y²` (one modular square root plus a
short Euclid run finds it). The six sextic twists of the curve then have
exactly the orders `p + 1 − t` for `t` in `±2x, ±(x + 3y), ±(x − 3y)`. So one
Cornacchia step per prime gives all six possible group orders with no point
counting, and a few scalar multiplications tell us which `b` lands on which
order. Scanning every `c` up to 10⁸ took about nine minutes on a 16-core
machine.

With that in hand, the findings are:

**Every one of these curves has GLV, so GLV can't pick the prime.** The
endomorphism exists for any `p ≡ 1 (mod 3)`, and the split quality is the same
everywhere: the reduced lattice basis always has determinant `n`, and the
worst-case half is at most `√n`, which is below 2¹⁹² whenever `n` fits in 384
bits. So "best prime for GLV" really comes
down to the other properties: the size of the fold constant, `p mod 4`, the
twist, and whether `b = 7` is kept.

**The twist cofactor can never be 1. The floor is 3.** Take a prime-order
curve with trace `t`, so `n = p + 1 − t`, and its quadratic twist has
`n' = p + 1 + t` points. Since `p = x² + 3y²`, we have `p ≡ x² ≡ 1 (mod 3)`,
so `x` isn't divisible by 3. Each of the six traces is congruent to `±x` or
`±2x` modulo 3, hence `t² ≡ 1`. Then `n·n' = (p + 1)² − t² ≡ 4 − 1 ≡ 0
(mod 3)`. So 3 divides `n` or `n'`, and it can't be the prime `n`. The scan
agrees: across 4,278 prime-order curves, no twist order is free of small
factors, and 3 is the smallest small-factor part seen (404 times).

**`c = 464,289` is confirmed as the first hit under the original rule.** For
all `c` up to 10⁸ it's also the only `b = 7`, `p ≡ 3 (mod 4)` curve with a
384-bit prime order and a twist of the form prime times at most 9. Its twist
cofactor is 9, not the optimal 3.

**The first `b = 7` curve with the optimal twist and `p ≡ 3 (mod 4)` is at
`c = 225,114,369`.** A second scan, restricted to `p ≡ 3 (mod 4)` and run out
to `c = 10⁹`, found it. That's the main curve. If
`p ≡ 1 (mod 4)` is acceptable there's an earlier one at `c = 42,367,239`, but
square roots there need Tonelli-Shanks instead of a single exponentiation,
which is the same trade secp224k1 made.

**The SECG rule for the smaller Koblitz curves looks like "first prime-order
hit" for three of the four.** SECG's primes have the form `2ᵏ − 2³² − c`.
Scanning `c` upward and stopping at the first prime for which any
`y² = x³ + b` has prime order reproduces `c = 4,553` (secp192k1), `6,803`
(secp224k1) and `977` (secp256k1) exactly. It doesn't reproduce secp160k1,
where four smaller `c` qualify. The choice of `b` isn't always the smallest
either: secp224k1 uses `b = 5`, and `b = 2` gives the same order. Applying
that rule at 384 bits gives `p = 2³⁸⁴ − 2³² − 9,971` with `b = 6`, which has
`p ≡ 1 (mod 4)` and a twist with small-factor part 345,567. On a 64-bit
machine the `2³²` term buys nothing over a plain `2³⁸⁴ − c`, so we don't
pursue that family.

**A 2-cycle exists for each curve.** Just as secq256k1 pairs with secp256k1,
the curve `y² = x³ + 5` over the field of size `n` has exactly `p` points for
the main curve. The partner is `b = 2` for the smallest-c curve and `b = 10`
for the `b = 11` one.

**Why the Lean group-order proof doesn't carry over.** The Lean proof for the
original candidate avoids Hasse's theorem. Its generator has prime order
`n > p`, every `x` gives at most two points, so the group has at most
`2p + 1 < 2n` elements, and Lagrange pins the order to `n`. That needs
`n > p`. For `p = 2³⁸⁴ − c` with small `c`, an `n` between `p` and 2³⁸⁴ would
need a negative trace of magnitude below `c`, whereas traces are around 2¹⁹².
So in practice any `n > p` overshoots 2³⁸⁴ and no longer fits in 48 bytes (no
row in the scan data has a 384-bit `n` above `p`), which is why the original
candidate carries the `2¹⁹²` term. For the newer candidates the group
order instead rests on the CM argument above plus a point of order `n`, which
`k384 verify` and `k384 params` check.

The raw search output is in `data/`. Each row is one prime-order curve.

## What was verified, and how

| Claim | Go (`k384`, tests) | Lean 4 + mathlib | PARI/GP |
|---|---|---|---|
| Lean-certified: p, n prime | probabilistic | **proven** (Lucas-Pratt) | script |
| Lean-certified: group order = n | CM + order-n point | **proven** | script (SEA) |
| Smallest-c: p, n prime | probabilistic | no | script |
| Smallest-c: group order = n | CM + order-n point | no | script (SEA) |
| Smallest-c: twist = 9 × P381 | checked | no | script |
| Smallest-c: field fold, β, λ, lattice, split < 2¹⁹² | checked | **proven** | script |
| Main and b = 11 curves: p, n prime | probabilistic | no | no |
| Main and b = 11 curves: group order = n | CM + order-n point | no | no |
| Main and b = 11 curves: twist = 3 × P383 | checked | no | no |
| Main and b = 11 curves: field fold, β, λ, lattice, split < 2¹⁹² | checked | **proven** | no |
| Limb arithmetic matches `math/big` | differential tests | no | no |

"Probabilistic" means Baillie-PSW plus 64 Miller-Rabin rounds from
`math/big`. "CM + order-n point" means: `n` is one of the six orders the CM
theory allows for this `p`, `n` is prime, and `n·G = 0` for a finite `G`. The
six orders lie within `4√p` of each other, so only one of them can be a
multiple of `n`, and the group order is `n`. (Hasse's bound alone would also
do. The CM orders are an extra consistency check.)

Everything in the Go and Lean columns was run for this repo. The Lean project
builds clean on Lean 4.26.0 with mathlib v4.26.0, and `Audit.lean` reports
only `propext`, `Classical.choice` and `Quot.sound`, with no `sorry`. The
`verify.gp` script comes from the original exploration and gives an
independent SEA point count. It was not re-run here, since PARI/GP wasn't
installed on the machine.

## The Go implementation

The root package implements the main curve, `p = 2³⁸⁴ − 225,114,369`, with the
low-level structure of libsecp256k1, adapted to what Go compiles well.

**Field.** Six 64-bit limbs. libsecp256k1 uses 5×52 limbs because portable C
can't reach the carry flag, and the spare bits let it put off carries. Go
exposes add-with-carry and the full 64×64 product through `math/bits`, and
the compiler turns both into single instructions, so saturated limbs are the
better fit here: 36 word products per multiplication instead of the 49 that
seven 56-bit limbs would need. Reduction uses the shape of the prime. A
768-bit product `lo + 2³⁸⁴·hi` folds to `lo + 225114369·hi` with six
single-word multiplies, and since the constant has 28 bits the leftover carry
folds in one more step. Squaring has its own routine (21 word products). Values are kept
weakly reduced, i.e. anywhere below 2³⁸⁴, and only normalized for comparison
and serialization. Inversion and square roots use fixed addition chains built
around the run of 356 one bits at the top of both exponents.

**Scalars.** Six limbs, always fully reduced. `2³⁸⁴ − n` has 193 bits, so a
768-bit product folds down by almost three limbs per round, the same idea as
libsecp256k1's 512-bit scalar reduction.

**Group.** Jacobian coordinates with the `a = 0` doubling (2M + 5S) and mixed
addition (7M + 4S).

**GLV split.** `k` is split as `k₁ + k₂·λ` using two precomputed multipliers
`g₁ = round(2⁵⁷⁶·B_y/n)` and `g₂ = round(2⁵⁷⁶·(−A_y)/n)`, so the division by
`n` becomes a multiply and a shift, as in libsecp256k1. Over 20,000 random
and edge-case scalars the halves never exceed 192 bits.

**Variable-base and double multiplication.** `DoubleScalarMult` computes
`a·P + b·G` Strauss-style: four wNAF streams (`P`, `λP`, `G`, `λG`) share one
run of about 193 doublings. The `λ` tables cost one field multiplication per
entry. The table of odd multiples of `P` is built with libsecp256k1's
effective-affine trick: we move to an isomorphic curve where `2P` is affine,
build the table with mixed additions, and rescale all entries to one shared
z, so the whole multiplication does no field inversion. The generator tables
(width 13, 2048 points each) are built once.

**Fixed-base multiplication.** `ScalarBaseMult` uses a table of every 4-bit
digit at every position, so it's 96 mixed additions and no doublings.

What's not done: there's no safegcd modular inverse (inversion is Fermat),
no signature scheme on top, no assembly, and **none of it is constant time**.
Table lookups index by secret digits and the addition formulas branch. Don't
use it for real keys.

### Benchmarks

Measured on an Apple M4 Max with Go 1.27.3 (`darwin/arm64`), pure Go, no
assembly. The machine was busy with other jobs during the run (load average
around 12 on 16 cores), so each figure is the fastest of 15 runs of
`go test -run xxx -bench . -benchtime 200ms -count 15`. Treat them as rough.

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

For scale, on the same machine in the same run:

| Baseline | Time |
|---|---:|
| Field multiplication with `math/big` | 227 ns |
| k·P with the `math/big` double-and-add in `curvesearch` | 1,304 µs |
| NIST P-384 k·P, Go standard library | 236.9 µs |
| NIST P-384 k·G, Go standard library | 72.6 µs |

The endomorphism makes `k·P` about 1.6x faster than the same code without it,
and a whole verification-shaped `a·P + b·G` costs only slightly more than one
`k·P`. The P-384 rows aren't a like-for-like comparison: the standard library
code is constant time and this package isn't. They show the ballpark for a
384-bit curve with no endomorphism.

## Which libsecp256k1 optimizations carry over

| Operation | Consequence at 384 bits |
|---|---|
| Field multiplication and squaring | The first fold is `L + 225114369·H`, with a 28-bit multiplier. The limb schedule and overflow bounds from 5×52 and 10×26 need replacing. This repo uses 6×64. |
| Scalar arithmetic | The single-word shortcut only applies modulo `p`. Modulo `n` the complement `2³⁸⁴ − n` has 193 bits, so reduction, parsing and inversion need their own bounds. |
| Arbitrary-point multiplication | `φ(x, y) = (βx, y)` is one multiplication, and `φ(P) = [λ]P` for every point since `G` generates the whole group. Interleaving the two half-length products takes about 192 doubling rounds. |
| Signature verification | The joint `aP + bG`, signed windows, mixed addition, precomputed generator multiples and `a = 0` doubling all apply. Tables are regenerated for 48-byte coordinates. |
| Signing and key generation | A fixed-generator table applies. A constant-time comb with blinding still has to be derived for the new parameters. |
| X-only keys and inversion | `p ≡ 3 (mod 4)`, so square roots are one exponentiation by `(p+1)/4` and a check. safegcd transfers with new bounds for 384-bit values. |

## GLV split and bound

A basis of the lattice `{(u, v) : u + λv ≡ 0 mod n}` for the main curve:

```text
A = (4426931732782146525873756167996138179436508151861783272776,
    -2756817100539413827891894226366311444892308428587373936637)
B = (2756817100539413827891894226366311444892308428587373936637,
     7183748833321560353765650394362449624328816580449157209413)
```

The determinant is `n`. For an integer `k`, round `k·B_y/n` and `−k·A_y/n` to
the nearest integers `u` and `v`, and set `(k₁, k₂) = (k, 0) − uA − vB`. Each
rounding error is at most one half, so `|kᵢ| ≤ (|Aᵢ| + |Bᵢ|)/2 < 2¹⁹²` in each
coordinate. `lean/K384/TwistOptimalB7.lean` proves this for every integer `k`
under exact rounding (`Preferred.lean` does the same for the smallest-c
curve). The Go code uses the reciprocal approximation instead. That moves `u`
and `v` by at most `2⁻¹⁹³` before rounding, and since `(|Aᵢ| + |Bᵢ|)/2` is at
most `0.8·2¹⁹²` here, the 2¹⁹² bound still holds. The comment on
`splitLambda` has the argument. It isn't formalized in Lean.

## Reproducing everything

```sh
# Check the published group orders, twists and GLV constants. Exits non-zero
# on a mismatch.
go run ./cmd/k384 verify

# Re-run the search. Columns: c, p mod 4, n < p, bits of n, smallest b,
# whether b = 7 has this order, small-factor part of the twist order, bits of
# the rest, whether the rest is prime, embedding degree check.
go run ./cmd/k384 search -to 1000000

# Full parameters for one candidate.
go run ./cmd/k384 params -c 225114369 -b 7

# Tests and benchmarks for the limb implementation.
go test ./...
go test -run xxx -bench . .

# Lean proofs. The first command fetches prebuilt mathlib files.
cd lean
lake exe cache get Mathlib.AlgebraicGeometry.EllipticCurve.Affine.Point Mathlib.NumberTheory.LucasPrimality Mathlib.Tactic.ReduceModChar Mathlib.Tactic.NormNum.Prime Mathlib.Tactic.LinearCombination Mathlib.Tactic.Linarith
lake build
lake env lean Audit.lean

# Independent point count with PARI/GP.
gp -fq verify.gp
```

`k384 lean -c <c> -b <b> -name <Name>` regenerates the GLV proof file for a
candidate. Its output for the smallest-c curve matches the hand-written
`Preferred.lean` constant for constant.

## Open items

  * Run `verify.gp`, and extend it to the twist-optimal curves.
  * A Lean proof of the group order for the `n < p` curves. Counting points on
    the curve and its twist together (they sum to `2p + 2`) would avoid Hasse.
  * Lucas-Pratt certificates for the newer primes, which need the
    factorizations of `p − 1` and `n − 1`.
  * A Lean proof of the bound for the reciprocal-based split.
  * Constant-time signing paths, safegcd, and a signature scheme.
  * A security review. The checks here establish the arithmetic. They aren't
    a cryptographic assessment, and CM discriminant −3 is the same structural
    trade secp256k1 makes.

## Sources

- [SEC 2 curve parameters](https://www.secg.org/sec2-v2.pdf)
- [libsecp256k1 implementation overview](https://github.com/bitcoin-core/secp256k1#implementation-details), [scalar split and error bounds](https://github.com/bitcoin-core/secp256k1/blob/master/src/scalar_impl.h), [joint multiplication](https://github.com/bitcoin-core/secp256k1/blob/master/src/ecmult_impl.h), [fixed-generator multiplication](https://github.com/bitcoin-core/secp256k1/blob/master/src/ecmult_gen_impl.h)
- [BIP340 point decoding](https://bips.dev/340/), [SafeCurves on twists](https://safecurves.cr.yp.to/twist.html)
- The original exploration lives on the `docs/k384-curves` branch of `Roasbeef/btcd`, and is imported here as the first commit.
