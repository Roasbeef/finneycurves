---
title: The Goose and Perennial link
type: verification
updated: 2026-12-06
sources: [field.go, lean-goose/lakefile.toml, lean-goose/regen.sh, lean-goose/K384Goose/Code/github_com/roasbeef/finneycurves.toml, lean-goose/K384Goose/Code/github_com/roasbeef/finneycurves.lean, lean-goose/K384Goose/Proof/Add64.lean, lean-goose/K384Goose/Proof/FoldCarry.lean, lean-goose/Audit.lean, lean/K384/Limbs/Field.lean]
---

# The Goose and Perennial link

The [limb proofs](limb-proofs.md) are about a model that this repo's own
extractor writes, and the extractor is tested, not verified. This page is
about a second route from the Go source into Lean that doesn't go through
it. [Perennial](https://github.com/mit-pdos/perennial) is a program logic
for Go built on Iris, and its Goose tool translates Go source to a term of a
language that Perennial gives a semantics to, with a heap, pointers, panics
and package initialization. The `lean-goose/` directory holds Goose's
translation of `field.go` and, so far, a proof about one function of it,
`foldCarry`.

## What is proven

For `foldCarry(r *[6]uint64, c uint64)`, as Goose translates it:

| Theorem | Statement |
|---|---|
| `math.bits.wp_Add64` | Goose's translation of the standard library's `bits.Add64` returns `x + y + c` and the word `((x & y) \| ((x \| y) &^ sum)) >> 63` |
| `math.bits.add64Carry_toNat` | for a carry in of zero or one, that word is `(x + y + c) / 2⁶⁴` |
| `wp_foldCarry` | given ownership of the array `r` points to, the call cannot panic or get stuck, and when it returns it leaves in the array exactly the six words that `K384.Limbs.Gen.foldCarry` computes from the old contents and `c` |
| `wp_foldCarry_rep` | when `(c + 1)·fieldC ≤ 2⁶⁴`, those six words are a representative, modulo `p`, of the old value plus `c·2³⁸⁴` |

`wp_foldCarry` is the statement that the extractor got this function right:
the model in `Gen.lean` and Goose's translation of the same source compute
the same words, for every input, with no bound on `c`. `wp_foldCarry_rep`
then follows from `foldCarry_spec` of the limb proofs with no new
arithmetic. The triples are partial correctness: they
don't say the call terminates, which for straight-line code is not in doubt.
`lean-goose/Audit.lean` prints the axioms of these theorems,
and each depends on `propext`, `Classical.choice` and `Quot.sound` only.

Perennial ships a translation of `math/bits` and proofs for `Mul64` and a
few other functions, and none for `Add64`, so the first two rows are new
here. The carry formula is proven by reading each top bit as a comparison
with 2⁶³. An earlier version used `bv_decide`, which is shorter and adds an
axiom that trusts the compiled SAT checker, so it was replaced.

## How it is built

`lean-goose/` is its own Lake package. It requires Perennial at commit
`e52e490`, the one the translation was generated with, and the `lean/`
package by path. Perennial and mathlib v4.36.0 pin the same revisions of
batteries and Qq, which is why the two build in one project: 8,577 jobs,
2,196 of them Perennial and iris-lean. The main `lean/` project doesn't
depend on any of this and builds as before.

`lean-goose/regen.sh` builds `goose` and `proofgen` from the Perennial
checkout that Lake fetched and reruns them. A config file next to the
output, `finneycurves.toml`, limits the translation to the field arithmetic and the imports to `math/bits` and `encoding/binary`. The field arithmetic is the declarations of `field.go`, the two `FieldVal`
methods that live elsewhere (`fieldSelect` in `ct.go` and `InverseVar` in
`modinv.go`) and the variable `fieldP`. Everything else in the package comes
out as an opaque constant with no body. The result is a 5,177-line module
with 28 translated function bodies, 26 of them from `field.go`, and 63
opaque declarations.

```sh
cd lean-goose
lake exe cache get   # prebuilt mathlib
lake build           # builds Perennial from source, which takes a while
lake env lean Audit.lean
./regen.sh           # after a change to field.go
```

## What this rests on

**Goose and Perennial's model of Go.** The theorems are about the term
Goose emits and the semantics Perennial assigns to it. That this matches
what the Go compiler does is Perennial's trust base, the same as for every
proof built on it. It replaces two of the three things the limb proofs rest
on: the extractor, and the read-off meaning of `bits.Add64`, which here is
derived from Go's own source for that function.

**The package assumptions.** The two `foldCarry` triples take the generated
class `Assumptions` of this package as a hypothesis, and `wp_Add64` takes the
one for `math/bits`. Such a class says that calling `foldCarry` runs the
translated body, and the like for the types. These are Goose's statements
about linking, not facts proven here, and nothing here shows that the class
for this package can be satisfied.

**Package initialization.** The precondition `isPkgInit` asks nothing of this
package beyond the initialization of the packages it imports, since
`foldCarry` reads no package variable. No
theorem says that running the package's initializer establishes anything.
A proof about a function that reads `fieldP` or the precomputed tables
would need that.

**Admitted instances that the proofs don't use.** `proofgen` emits `sorry`
for the memory representation of each opaque type, 22 in all. The audit
shows that none of the four theorems depends on them.

## What isn't covered

Aliasing is handled where the limb model ignores it: the triple takes one
array, and Perennial's separation logic would refuse a call that needed the
same memory twice. `foldCarry` has a single pointer argument, so this
proof doesn't exercise that yet.

The other 27 translated functions have no proof. Each needs a triple like
`wp_foldCarry` that walks the translated body and ends in the pure equation
with its `Gen` counterpart, after which the arithmetic theorem already
proven applies. The `foldCarry` proof is about 65 lines of tactic script
for 15 word operations. `mul6` has 203, and it needs a specification of
`bits.Mul64` in the same shape, which Perennial has.

The rest of the package was not translated for this. A trial on the whole
root package, before the config file limited it, translated everything
except eleven statements: ten struct assignments between two memory
locations (seven in `group.go`, two in `ecmult.go`, one in `scalar.go`),
which Goose refuses because the Go compiler doesn't promise copy semantics
when the two sides overlap, and one package-level initializer in
`schnorr.go`. Perennial also has no translation of `crypto/sha512`, which
`schnorr.go` imports.
