# Wiki index

Every page in `docs/wiki/`, one line each. Start with the overview. The
conventions for these pages are in [AGENTS.md](../AGENTS.md), and the history
of changes is in [log.md](log.md).

## Start here

- [Overview](wiki/overview.md): what the project is, where it stands, and how the pages fit together.
- [Open questions](wiki/open-questions.md): what hasn't been verified, built or decided.

## Curves

- [secp384k1 (main curve)](wiki/curves/secp384k1.md): `y² = x³ + 7` over `p = 2³⁸⁴ − 225,114,369`, twist 3 × P383. The curve the code implements. Nicknamed Finney-384.
- [Smallest-c curve](wiki/curves/smallest-c.md): `p = 2³⁸⁴ − 464,289`, twist 9 × P381. The original preferred candidate.
- [Twist-optimal curve with b = 11](wiki/curves/twist-optimal-b11.md): `p = 2³⁸⁴ − 3,474,933`. First twist-optimal curve when `b` is free.
- [Lean-certified curve](wiki/curves/lean-certified.md): `p = 2³⁸⁴ − 2¹⁹² − 7,036,553`. The only one with a full machine-checked group order.
- [Lead from the six-twist scoring](wiki/curves/invalid-point-lead.md): `p = 2³⁸⁴ − 326,392,185`, `b = 7`, twist 9 × P381. Best fully factored row against unchecked points. Not a candidate.
- [512-bit candidate](wiki/curves/secp512k1-candidate.md): `p = 2⁵¹² − 314,258,493`, twist 3 × P511. First hit of the main rule at 512 bits. Nicknamed Finney-512. Parameters proven in Lean, implemented in `secp512k1/`.

## Concepts

- [Selection rules](wiki/concepts/selection-rules.md): the candidate rules and the first hit of each.
- [Group orders from complex multiplication](wiki/concepts/cm-order-computation.md): how the search gets group orders without counting points.
- [Twist security and the cofactor floor of 3](wiki/concepts/twist-security.md): why the quadratic twist matters and why 3 × prime is the best possible.
- [The six twists and invalid-curve attacks](wiki/concepts/six-twists.md): the cubic and sextic twists the rule ignores, the attack cost for each curve, and every scanned row scored against it.
- [The GLV endomorphism](wiki/concepts/glv-endomorphism.md): the map, the split, its bound, and why every candidate has it.
- [Which libsecp256k1 techniques carry over](wiki/concepts/libsecp256k1-techniques.md): each technique, the property it needs, and whether it's implemented.
- [2-cycle partner curves](wiki/concepts/two-cycle.md): the secq-style partner of each candidate. Nicknamed Hal-384 and Hal-512.
- [How SECG seems to have picked its Koblitz primes](wiki/concepts/secg-selection-rule.md): a first-hit rule that reproduces three of the four SECG primes.

## Implementation

- [Field arithmetic](wiki/implementation/field-arithmetic.md): six saturated limbs, two carry chains per row, one-word fold, weak reduction.
- [Scalar arithmetic](wiki/implementation/scalar-arithmetic.md): reduction modulo `n` by its 193-bit complement.
- [Group operations and point multiplication](wiki/implementation/point-multiplication.md): Jacobian formulas, wNAF, Strauss, the shared-z table, the fixed-base table.
- [Modular inversion (safegcd)](wiki/implementation/inversion.md): the divstep inverse, constant-time and variable-time, and why 18 batches.
- [Constant-time signing path](wiki/implementation/constant-time.md): complete addition, masked lookups, and what the claim does and doesn't cover.
- [Schnorr signatures](wiki/implementation/schnorr.md): BIP340 moved to 48-byte keys and SHA-384.
- [SIMD](wiki/implementation/simd.md): where Go's experimental `simd` package lost (field multiplication) and won (table lookup), on NEON and AVX2.
- [The eight-limb package (secp512k1)](wiki/implementation/secp512k1-package.md): what the 512-bit port changed beyond the width, and how it's tested.
- [Benchmarks](wiki/implementation/benchmarks.md): timings on an M4 Max, with baselines, and both curves on an M4 Max and an Intel i9-13900K.

## Verification

- [Verification status](wiki/verification/status.md): which claim is checked by Go, Lean or PARI/GP, and what was actually run.
- [Lean proofs](wiki/verification/lean-proofs.md): what the Lean project proves for each curve, including the group order and embedding degree of the main curve and of the 512-bit candidate, and how to run it.
- [Lean proofs of the limb arithmetic](wiki/verification/limb-proofs.md): the model extracted from the Go, the nineteen theorems about field and scalar code, what they rest on, and what they leave out.
- [The Goose and Perennial link](wiki/verification/goose-link.md): Goose's translation of `field.go`, the weakest-precondition proof that `foldCarry` matches the limb model, how the package is built and what it rests on.

## Sources

- [The original k384 write-up](wiki/sources/original-writeup.md): the btcd branch documents this repo grew from, and the status of each claim. (2026-12-04)
- [Independent implementation review](wiki/sources/implementation-review.md): findings of the adversarial review and what was done about each. (2026-12-05)
- [Search output](wiki/sources/search-data.md): the scan files, their columns, and what they show. (2026-12-05)
- [Second implementation review](wiki/sources/second-review.md): the review of the faster arithmetic, safegcd, the signing path and Schnorr. (2026-12-06)
