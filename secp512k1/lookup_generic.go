package secp512k1

// baseLookupGeneric sets r to entry d-1 of a fixed-base table row, reading
// every entry. For d = 0 it leaves r as the all-zero value, which is not a
// point. It is the portable version, and the reference the vector versions are
// tested against.
func baseLookupGeneric(r *AffinePoint, row *[1<<baseWindow - 1]AffinePoint,
	d uint64) {

	var x, y [8]uint64
	for j := range row {
		mask := ctEq(uint64(j+1), d)
		for i := 0; i < 8; i++ {
			x[i] |= row[j].X.n[i] & mask
			y[i] |= row[j].Y.n[i] & mask
		}
	}
	r.X.n, r.Y.n = x, y
	r.Infinity = false
}
