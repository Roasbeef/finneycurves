---
title: Scalar arithmetic
type: implementation
updated: 2026-12-05
sources: [scalar.go, secp384k1_test.go, docs/raw/2026-12-05-implementation-review.md]
---

# Scalar arithmetic

`scalar.go` implements the integers modulo the group order `n` as the type
`Scalar`: six 64-bit limbs, always fully reduced.

## Reduction

The one-word fold from [field arithmetic](field-arithmetic.md) doesn't apply
here, because `n` isn't close to a power of two in the same way. But it's
close enough to help. The complement

```text
D = 2³⁸⁴ − n
```

has 193 bits, and `2³⁸⁴ ≡ D (mod n)`. So a wide value folds by multiplying
its high part by `D` and adding it to the low part, which shrinks it by
almost three limbs per round. This is the scheme libsecp256k1 uses to reduce
a 512-bit product with its 129-bit complement.

`reduceWide` takes a 768-bit product down in four rounds:

| Round | Folds | Result is below |
|---|---|---|
| 1 | the top six limbs | 2³⁸⁴ + 2⁵⁷⁷ (ten limbs) |
| 2 | the top four limbs | 2³⁸⁴ + 2³⁸⁷ (seventh limb below 9) |
| 3 | the small seventh limb | may carry out once |
| 4 | that carry | below 2³⁸⁴ |

A final conditional subtraction of `n` (`reduceOnce`) finishes. It's
implemented as "add `D` and see whether it carries", which avoids a
comparison.

The fourth round exists because `D` has 193 bits, not 192 or fewer. With the
[smallest-c curve](../curves/smallest-c.md), whose `D` has 191 bits, three
rounds were enough.

## Other operations

`Inverse` raises to `n − 2` with a fixed 4-bit window. The exponent is
public, so branching on its digits leaks nothing about the input. It costs
about 38 µs, which is slow. Only an ECDSA-style verifier would need it per
signature, and safegcd is the fix
([open questions](../open-questions.md)).

`IsHigh` compares against `(n − 1)/2`. The GLV split uses it to turn each
half into a magnitude and a sign
([GLV](../concepts/glv-endomorphism.md)).

## How it's tested

`TestScalarArithmetic` checks every operation against `math/big`.
`TestScalarReduceWide` feeds the reduction 768-bit inputs that a product of
two reduced scalars can't reach: 2,000 mixed patterns, plus all 4,096
combinations of all-zero and all-one limbs, which hit the largest carry each
round can see.

The [independent review](../sources/implementation-review.md) checked the
three-round version for the earlier prime. The four-round version was written
afterwards and has not had a second reviewer. Its bounds are in the comments
of `reduceWide` and the table above.
