---
title: Selection rules
type: concept
updated: 2026-12-17
sources: [docs/raw/data, cmd/k384/main.go, docs/raw/2026-12-04-k384-writeup.md]
---

# Selection rules

A curve nobody can accuse of being cooked needs a rule simple enough that
anyone can re-run it and land on the same parameters. This page lists the
rules the project considered and the first hit of each.

All of them scan `p = 2³⁸⁴ − c` upward in `c` and share these requirements:
`p` is prime, `p ≡ 1 (mod 3)` so the curve is ordinary and has the
[endomorphism](glv-endomorphism.md), and the group order `n` is a 384-bit
prime, so the cofactor is one and scalars fit in 48 bytes.

| Rule | Extra requirements | First c | Curve |
|---|---|---:|---|
| Twist-optimal, b = 7 | `p ≡ 3 (mod 4)`, `b = 7`, twist = 3 × prime | 225,114,369 | [secp384k1](../curves/secp384k1.md) |
| Original | `p ≡ 3 (mod 4)`, `b = 7`, twist = prime × (at most 9) | 464,289 | [smallest-c](../curves/smallest-c.md) |
| Twist-optimal, any b | `p ≡ 3 (mod 4)`, smallest `b`, twist = 3 × prime | 3,474,933 | [b = 11](../curves/twist-optimal-b11.md) |
| Twist-optimal, b = 7, any p mod 4 | `b = 7`, twist = 3 × prime | 42,367,239 | not adopted |
| No twist requirement, b = 7 | `p ≡ 3 (mod 4)`, `b = 7` | 170,937 | not adopted |
| Twist-optimal, b = 7, secq-shaped partner | the first row, and `y² = x³ + 7` over F_n has `p` points | 280,709,265 | not adopted, see [2-cycles](two-cycle.md) |

The first row is the main curve. Its rule differs from the original in one
place: "at most 9" becomes "exactly 3", and 3 isn't a choice, it's the
[floor](twist-security.md). That removes the only tunable number.

`c = 42,367,239` has `p ≡ 1 (mod 4)`. Square roots there need Tonelli-Shanks
instead of one exponentiation, the same trade secp224k1 made, and x-only
keys get clumsier. `c = 170,937` has twist cofactor 507, and `c = 308,133`
has twist 3 times a composite.

None of these rules looks at the cubic and sextic twists. How each first
hit, and every other scanned row, fares against an unchecked point is on
[the six twists page](six-twists.md).

## Things that don't distinguish candidates

GLV. Every curve in the table has it, and the split quality is the same for
all of them. See [the GLV page](glv-endomorphism.md).

The size of `c`, within reason. Any `c` below 2³² folds with a single-word
multiply. See [field arithmetic](../implementation/field-arithmetic.md).

## Other prime shapes

SECG's own Koblitz primes are `2ᵏ − 2³² − c`. On a 64-bit machine the `2³²`
term buys nothing over a plain `2³⁸⁴ − c`, so the project doesn't use it. The
first hit of [SECG's apparent rule](secg-selection-rule.md) at 384 bits is
recorded on that page.

The [Lean-certified curve](../curves/lean-certified.md) uses
`2³⁸⁴ − 2¹⁹² − c` for a reason specific to its proof.

## The same rules at 512 bits

The scan was repeated with `p = 2⁵¹² − c`, `p ≡ 3 (mod 4)` only, for every
`c` up to 10⁹. Each rule's first hit:

| Rule | First c | Note |
|---|---:|---|
| `b = 7`, no twist requirement | 521,577 | twist is 3 times a composite |
| Twist = 3 × prime, any `b` | 115,401,765 | `b = 3` |
| Twist = 3 × prime, `b = 7` | 314,258,493 | [512-bit candidate](../curves/secp512k1-candidate.md) |

The last row is the main curve's rule. Its first hit also has a `b = 7`
[2-cycle partner](two-cycle.md), which the rule doesn't ask for.

## How far the scans went

Every odd `c` up to 10⁸, and every `c` with `p ≡ 3 (mod 4)` from 10⁸ to 10⁹.
The output is in `docs/raw/data` and summarized on the
[search data](../sources/search-data.md) page. The 512-bit scan covered
every `c` with `p ≡ 3 (mod 4)` up to 10⁹.
