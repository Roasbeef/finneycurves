import K512.Curve
import K512.Glv

/-! The 512-bit candidate y² = x³ + 7 over p = 2^512 - 314258493. `K512.Curve`
proves the primes, the group order, the twist order and the embedding degree.
`K512.Glv` proves the field fold and the GLV split bound. The files reuse the
chain, counting and primality lemmas of the `K384` library, none of which
mentions a field size. -/
