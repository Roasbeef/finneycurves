---
title: Field arithmetic
type: implementation
updated: 2026-12-05
sources: [field.go, secp384k1_test.go, docs/raw/2026-12-05-implementation-review.md]
---

# Field arithmetic

`field.go` implements the integers modulo `p = 2³⁸⁴ − 225,114,369` as the
type `FieldVal`.

## Six saturated limbs

A `FieldVal` is six 64-bit limbs, little-endian, using all 64 bits of each.

libsecp256k1 made the opposite choice. Its 64-bit field uses five 52-bit
limbs, leaving 12 spare bits per limb, because portable C has no way to read
the carry flag and the spare bits let additions skip carry propagation
altogether. Go doesn't have that problem. `bits.Add64` and `bits.Mul64` give
add-with-carry and the full 128-bit product, and the compiler turns each into
a single instruction. With carries cheap, saturated limbs win on
multiplication: 36 word products for 6×64 against 49 for the 7×56 layout that
384 bits would need.

The trade is that additions do propagate carries. An addition costs about
5 ns against 27 ns for a multiplication
([benchmarks](benchmarks.md)), and the point formulas are dominated by
multiplications, so it's a good trade here. Nobody has measured a lazy-limb
variant in Go to confirm that. It's on the
[open questions](../open-questions.md) list.

## Reduction

Since `2³⁸⁴ ≡ 225114369 (mod p)`, a 768-bit product `lo + 2³⁸⁴·hi` reduces to
`lo + 225114369·hi`. That's six single-word multiplies and one carry chain
(`reduce`). The constant has 28 bits, so the carry out of that fold is below
2²⁹, and folding it once more is a single multiply into the low limb
(`foldCarry`). A last carry out of that second fold can only happen when the
value has wrapped to something tiny, so adding the constant one more time
can't overflow.

## Weak reduction

Operations return any representative below 2³⁸⁴, which may exceed `p` by
less than the fold constant. Every operation accepts such inputs.
`Normalize` produces the canonical value, and only comparison
(`Equal`, `IsZero`, `IsOdd`) and serialization (`Bytes`) call it. This is
the same idea as libsecp256k1's magnitude tracking, reduced to its simplest
case: there's one magnitude, and it never grows.

## Squaring

`sqr6` computes the 15 cross products once, doubles them with a shift, and
adds the 6 diagonal squares, for 21 word products instead of 36. Squaring
runs at about 22 ns.

## Inversion and square roots

Both are fixed exponentiations. The exponents share a long run of one bits
at the top:

```text
p − 2     = (2³⁵⁶ − 1)·2²⁸ + 0x29506fd
(p + 1)/4 = (2³⁵⁶ − 1)·2²⁶ + 0xa541c0
```

`pow2_356m1` computes `a^(2³⁵⁶ − 1)` with an addition chain that builds runs
of 1, 2, 3, 6, 12, 24, 48, 96 and 192 ones and joins
192 + 96 + 48 + 12 + 6 + 2. A square-and-multiply over the low bits finishes
each exponent. `Sqrt` squares its result to check that the input was a
square, which works because `p ≡ 3 (mod 4)`.

Inversion costs about 9.5 µs. libsecp256k1 replaced its Fermat inversion
with safegcd, which would be several times faster here too. The scalar
multiplication paths don't invert at all (see
[point multiplication](point-multiplication.md)), so this mostly matters for
converting results to affine.

## How it's tested

`TestFieldArithmetic` runs every operation against `math/big` on a set of
inputs chosen to stress the weak reduction: 0, 1, the fold constant, `p − 1`,
`p`, `p + 1`, `2³⁸⁴ − 1`, limbs that are all zeros or all ones, and random
values. It also checks that results don't depend on the output aliasing an
input. The [independent review](../sources/implementation-review.md) derived
the carry bounds by hand for the earlier prime, where the fold constant had
19 bits. The bounds for 28 bits follow the same argument with larger
numbers, and the comments in `field.go` state them.
