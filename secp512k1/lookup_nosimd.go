//go:build !goexperiment.simd || !(arm64 || amd64)

package secp512k1

// baseLookup sets r to entry d-1 of a fixed-base table row, reading every
// entry. For d = 0 it leaves r as the all-zero value, which is not a point.
func baseLookup(r *AffinePoint, row *[1<<baseWindow - 1]AffinePoint,
	d uint64) {

	baseLookupGeneric(r, row, d)
}
