---
title: SIMD
type: implementation
updated: 2026-12-06
sources: [lookup_simd_arm64.go, lookup_generic.go, secp512k1/lookup_simd_amd64.go, secp512k1/lookup_simd_arm64.go, docs/raw/2026-12-05-bench-512]
---

# SIMD

Go 1.27 ships an experimental `simd` package, with `simd/archsimd` exposing
NEON on arm64. It only exists when building with `GOEXPERIMENT=simd`. We
tried it in two places. One was a clear loss and one a clear win.

## Field multiplication: no

NEON has no 64×64→128 multiply. The widest is 32×32→64, two per
instruction (`Uint32x4.MulWidenLo`). A 384-bit product in vector form
therefore needs 14 limbs of 28 bits and 196 partial products, against 36
for the scalar code with 64-bit limbs.

A test kernel that computed only the 27 column sums of that 14×14 product,
with no carry propagation, no reduction and no conversion from 64-bit limbs,
took about 69 ns on an M4 Max. The whole scalar product took about 17 ns at
the time and takes under 8 ns now ([field arithmetic](field-arithmetic.md)).
The kernel was not tuned, but a 4x to 8x gap on an incomplete operation left
nothing to tune towards. Apple's cores multiply 64-bit integers too well for
this to pay.

This would likely come out differently on x86-64 with AVX-512 IFMA, which
has a 52-bit multiply-accumulate across eight lanes. That wasn't tried,
since there was no such machine to measure on.

## Constant-time table lookup: yes

The [signing path](constant-time.md) reads all 15 entries of a table row and
keeps one by masking. That's pure load, AND and OR, which is what vector
units are for. `lookup_simd_arm64.go` does it two limbs at a time and is
built only with `GOEXPERIMENT=simd` on arm64. Every other build uses
`lookup_generic.go`.

The lookup went from about 57 ns to about 15 ns, and signing got about 13%
faster. Current figures are on the [benchmarks](benchmarks.md) page.

```sh
GOEXPERIMENT=simd go test ./...
GOEXPERIMENT=simd go test -run xxx -bench 'Schnorr|BaseLookup' .
```

Both builds run the same tests.

## AVX2 and AVX-512, in the 512-bit package

The [eight-limb package](secp512k1-package.md) has the same lookup for
amd64, in `secp512k1/lookup_simd_amd64.go`. The AVX2 version holds a
coordinate in two 256-bit vectors. The AVX-512 version holds it in one,
since eight limbs are exactly 512 bits. The build picks one at start-up from
the CPU's feature flags and falls back to the portable code.

On an Intel i9-13900K the AVX2 lookup takes 25.0 ns against 105 ns for the
portable one, and signing gets about 12% faster
([benchmarks](benchmarks.md)). That CPU has no AVX-512, so the AVX-512
version is compiled and vetted and has never run. A machine with AVX-512
would also be the place to try the IFMA multiplier mentioned above. Go's
`simd` package doesn't expose IFMA or a 64×64→128 multiply on amd64, so a
vector field multiplier there would be built from 32-bit products, and it
wasn't attempted.

The root package was not given an amd64 vector lookup.
