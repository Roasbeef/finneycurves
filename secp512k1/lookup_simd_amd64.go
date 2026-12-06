//go:build goexperiment.simd && amd64

package secp512k1

import "simd/archsimd"

// The vector lookups are chosen once from the CPU's feature flags, which are
// public, so the choice doesn't depend on any secret.
var (
	haveAVX512 = archsimd.X86.AVX512()
	haveAVX2   = archsimd.X86.AVX2()
)

// baseLookup sets r to entry d-1 of a fixed-base table row, reading every
// entry. For d = 0 it leaves r as the all-zero value, which is not a point.
func baseLookup(r *AffinePoint, row *[1<<baseWindow - 1]AffinePoint,
	d uint64) {

	switch {
	case haveAVX512:
		baseLookupAVX512(r, row, d)
	case haveAVX2:
		baseLookupAVX2(r, row, d)
	default:
		baseLookupGeneric(r, row, d)
	}
}

// baseLookupAVX2 is baseLookup with 256-bit vectors. It masks and accumulates
// four limbs per instruction, so a coordinate of eight limbs takes two
// vectors.
func baseLookupAVX2(r *AffinePoint, row *[1<<baseWindow - 1]AffinePoint,
	d uint64) {

	var x0, x1, y0, y1 archsimd.Uint64x4
	for j := range row {
		mask := archsimd.BroadcastUint64x4(ctEq(uint64(j+1), d))
		e := &row[j]

		x0 = x0.Or(archsimd.LoadUint64x4Array((*[4]uint64)(e.X.n[0:4])).And(mask))
		x1 = x1.Or(archsimd.LoadUint64x4Array((*[4]uint64)(e.X.n[4:8])).And(mask))
		y0 = y0.Or(archsimd.LoadUint64x4Array((*[4]uint64)(e.Y.n[0:4])).And(mask))
		y1 = y1.Or(archsimd.LoadUint64x4Array((*[4]uint64)(e.Y.n[4:8])).And(mask))
	}

	x0.StoreArray((*[4]uint64)(r.X.n[0:4]))
	x1.StoreArray((*[4]uint64)(r.X.n[4:8]))
	y0.StoreArray((*[4]uint64)(r.Y.n[0:4]))
	y1.StoreArray((*[4]uint64)(r.Y.n[4:8]))
	r.Infinity = false

	// The scalar code that follows uses SSE encodings, which are slow while
	// the upper halves of the vector registers are in use.
	archsimd.ClearAVXUpperBits()
}

// baseLookupAVX512 is baseLookup with 512-bit vectors. A coordinate of eight
// limbs is exactly one vector.
func baseLookupAVX512(r *AffinePoint, row *[1<<baseWindow - 1]AffinePoint,
	d uint64) {

	var x, y archsimd.Uint64x8
	for j := range row {
		mask := archsimd.BroadcastUint64x8(ctEq(uint64(j+1), d))
		e := &row[j]

		x = x.Or(archsimd.LoadUint64x8Array(&e.X.n).And(mask))
		y = y.Or(archsimd.LoadUint64x8Array(&e.Y.n).And(mask))
	}

	x.StoreArray(&r.X.n)
	y.StoreArray(&r.Y.n)
	r.Infinity = false

	archsimd.ClearAVXUpperBits()
}
