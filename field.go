package secp384k1

import (
	"encoding/binary"
	"math/bits"
)

// fieldC is the constant in the field prime p = 2^384 - fieldC. Since 2^384
// = fieldC mod p, a 768-bit product lo + 2^384*hi reduces to lo + fieldC*hi
// with six single-word multiplications. The constant has 28 bits, so the
// carry out of that fold is below 2^29 and a second, one-limb fold finishes
// the reduction.
const fieldC = 225114369

// FieldVal is an element of the field of integers modulo p = 2^384 -
// 225114369,
// stored as six 64-bit limbs in little-endian order.
//
// libsecp256k1 uses 5x52 limbs because portable C cannot reach the carry flag,
// and the spare bits let it defer carries. Go exposes add-with-carry and the
// full 64x64 product through math/bits, and the compiler turns both into
// single instructions. That makes saturated limbs the better fit here: a
// multiplication is 36 word products instead of the 49 that seven 56-bit limbs
// would take.
//
// A FieldVal is weakly reduced. Every operation returns a value in [0, 2^384),
// which may exceed p by less than fieldC. Normalize brings it into [0, p).
// Operations accept weakly reduced inputs, so normalization is only needed
// before comparing or serializing.
type FieldVal struct {
	n [6]uint64
}

// mulAdd returns a*b + t + c as a two-word value. The sum cannot overflow 128
// bits because (2^64-1)^2 + 2*(2^64-1) = 2^128 - 1.
func mulAdd(a, b, t, c uint64) (hi, lo uint64) {
	hi, lo = bits.Mul64(a, b)
	var cc uint64
	lo, cc = bits.Add64(lo, t, 0)
	hi += cc
	lo, cc = bits.Add64(lo, c, 0)
	hi += cc

	return hi, lo
}

// mul6 sets t to the 768-bit product a*b.
func mul6(t *[12]uint64, a, b *[6]uint64) {
	var c uint64

	a0 := a[0]
	c, t[0] = bits.Mul64(a0, b[0])
	c, t[1] = mulAdd(a0, b[1], 0, c)
	c, t[2] = mulAdd(a0, b[2], 0, c)
	c, t[3] = mulAdd(a0, b[3], 0, c)
	c, t[4] = mulAdd(a0, b[4], 0, c)
	c, t[5] = mulAdd(a0, b[5], 0, c)
	t[6] = c

	for i := 1; i < 6; i++ {
		ai := a[i]
		c, t[i] = mulAdd(ai, b[0], t[i], 0)
		c, t[i+1] = mulAdd(ai, b[1], t[i+1], c)
		c, t[i+2] = mulAdd(ai, b[2], t[i+2], c)
		c, t[i+3] = mulAdd(ai, b[3], t[i+3], c)
		c, t[i+4] = mulAdd(ai, b[4], t[i+4], c)
		c, t[i+5] = mulAdd(ai, b[5], t[i+5], c)
		t[i+6] = c
	}
}

// sqr6 sets t to the 768-bit square a*a. It computes the 15 products a[i]*a[j]
// with i < j once, doubles them, and adds the six squares a[i]^2, for 21 word
// products instead of 36.
func sqr6(t *[12]uint64, a *[6]uint64) {
	var c uint64

	c, t[1] = bits.Mul64(a[0], a[1])
	c, t[2] = mulAdd(a[0], a[2], 0, c)
	c, t[3] = mulAdd(a[0], a[3], 0, c)
	c, t[4] = mulAdd(a[0], a[4], 0, c)
	c, t[5] = mulAdd(a[0], a[5], 0, c)
	t[6] = c

	c, t[3] = mulAdd(a[1], a[2], t[3], 0)
	c, t[4] = mulAdd(a[1], a[3], t[4], c)
	c, t[5] = mulAdd(a[1], a[4], t[5], c)
	c, t[6] = mulAdd(a[1], a[5], t[6], c)
	t[7] = c

	c, t[5] = mulAdd(a[2], a[3], t[5], 0)
	c, t[6] = mulAdd(a[2], a[4], t[6], c)
	c, t[7] = mulAdd(a[2], a[5], t[7], c)
	t[8] = c

	c, t[7] = mulAdd(a[3], a[4], t[7], 0)
	c, t[8] = mulAdd(a[3], a[5], t[8], c)
	t[9] = c

	c, t[9] = mulAdd(a[4], a[5], t[9], 0)
	t[10] = c

	// Double the cross terms.
	t[11] = t[10] >> 63
	t[10] = t[10]<<1 | t[9]>>63
	t[9] = t[9]<<1 | t[8]>>63
	t[8] = t[8]<<1 | t[7]>>63
	t[7] = t[7]<<1 | t[6]>>63
	t[6] = t[6]<<1 | t[5]>>63
	t[5] = t[5]<<1 | t[4]>>63
	t[4] = t[4]<<1 | t[3]>>63
	t[3] = t[3]<<1 | t[2]>>63
	t[2] = t[2]<<1 | t[1]>>63
	t[1] = t[1] << 1

	// Add the squares on the diagonal.
	var hi, lo uint64
	hi, t[0] = bits.Mul64(a[0], a[0])
	t[1], c = bits.Add64(t[1], hi, 0)
	hi, lo = bits.Mul64(a[1], a[1])
	t[2], c = bits.Add64(t[2], lo, c)
	t[3], c = bits.Add64(t[3], hi, c)
	hi, lo = bits.Mul64(a[2], a[2])
	t[4], c = bits.Add64(t[4], lo, c)
	t[5], c = bits.Add64(t[5], hi, c)
	hi, lo = bits.Mul64(a[3], a[3])
	t[6], c = bits.Add64(t[6], lo, c)
	t[7], c = bits.Add64(t[7], hi, c)
	hi, lo = bits.Mul64(a[4], a[4])
	t[8], c = bits.Add64(t[8], lo, c)
	t[9], c = bits.Add64(t[9], hi, c)
	hi, lo = bits.Mul64(a[5], a[5])
	t[10], c = bits.Add64(t[10], lo, c)
	t[11], _ = bits.Add64(t[11], hi, c)
}

// reduce sets r to a weakly reduced representative of the 768-bit value t.
func reduce(r *[6]uint64, t *[12]uint64) {
	// First fold: r = lo + fieldC*hi, with the overflow left in c.
	var c uint64
	c, r[0] = mulAdd(t[6], fieldC, t[0], 0)
	c, r[1] = mulAdd(t[7], fieldC, t[1], c)
	c, r[2] = mulAdd(t[8], fieldC, t[2], c)
	c, r[3] = mulAdd(t[9], fieldC, t[3], c)
	c, r[4] = mulAdd(t[10], fieldC, t[4], c)
	c, r[5] = mulAdd(t[11], fieldC, t[5], c)

	// Second fold: c is below 2^29, so c*fieldC fits in one word.
	foldCarry(r, c)
}

// foldCarry adds c*2^384 to r modulo p, for c*fieldC below 2^64.
func foldCarry(r *[6]uint64, c uint64) {
	var cc uint64
	r[0], cc = bits.Add64(r[0], c*fieldC, 0)
	r[1], cc = bits.Add64(r[1], 0, cc)
	r[2], cc = bits.Add64(r[2], 0, cc)
	r[3], cc = bits.Add64(r[3], 0, cc)
	r[4], cc = bits.Add64(r[4], 0, cc)
	r[5], cc = bits.Add64(r[5], 0, cc)

	// A carry here means the sum wrapped past 2^384, which leaves a value
	// below c*fieldC. Adding fieldC once more cannot carry again.
	r[0] += cc * fieldC
}

// Mul sets f = a*b and returns f.
func (f *FieldVal) Mul(a, b *FieldVal) *FieldVal {
	var t [12]uint64
	mul6(&t, &a.n, &b.n)
	reduce(&f.n, &t)

	return f
}

// Square sets f = a^2 and returns f.
func (f *FieldVal) Square(a *FieldVal) *FieldVal {
	var t [12]uint64
	sqr6(&t, &a.n)
	reduce(&f.n, &t)

	return f
}

// squareN sets f = a^(2^k) and returns f.
func (f *FieldVal) squareN(a *FieldVal, k int) *FieldVal {
	f.Square(a)
	for i := 1; i < k; i++ {
		f.Square(f)
	}

	return f
}

// Add sets f = a + b and returns f.
func (f *FieldVal) Add(a, b *FieldVal) *FieldVal {
	var c uint64
	f.n[0], c = bits.Add64(a.n[0], b.n[0], 0)
	f.n[1], c = bits.Add64(a.n[1], b.n[1], c)
	f.n[2], c = bits.Add64(a.n[2], b.n[2], c)
	f.n[3], c = bits.Add64(a.n[3], b.n[3], c)
	f.n[4], c = bits.Add64(a.n[4], b.n[4], c)
	f.n[5], c = bits.Add64(a.n[5], b.n[5], c)
	foldCarry(&f.n, c)

	return f
}

// Sub sets f = a - b and returns f.
func (f *FieldVal) Sub(a, b *FieldVal) *FieldVal {
	var bw uint64
	f.n[0], bw = bits.Sub64(a.n[0], b.n[0], 0)
	f.n[1], bw = bits.Sub64(a.n[1], b.n[1], bw)
	f.n[2], bw = bits.Sub64(a.n[2], b.n[2], bw)
	f.n[3], bw = bits.Sub64(a.n[3], b.n[3], bw)
	f.n[4], bw = bits.Sub64(a.n[4], b.n[4], bw)
	f.n[5], bw = bits.Sub64(a.n[5], b.n[5], bw)

	// A borrow means the limbs hold a - b + 2^384, which is fieldC too
	// large modulo p.
	f.n[0], bw = bits.Sub64(f.n[0], bw*fieldC, 0)
	f.n[1], bw = bits.Sub64(f.n[1], 0, bw)
	f.n[2], bw = bits.Sub64(f.n[2], 0, bw)
	f.n[3], bw = bits.Sub64(f.n[3], 0, bw)
	f.n[4], bw = bits.Sub64(f.n[4], 0, bw)
	f.n[5], bw = bits.Sub64(f.n[5], 0, bw)

	// A second borrow leaves a value within fieldC of 2^384, so taking
	// fieldC off the low limb cannot borrow again.
	f.n[0] -= bw * fieldC

	return f
}

// Negate sets f = -a and returns f.
func (f *FieldVal) Negate(a *FieldVal) *FieldVal {
	var zero FieldVal
	return f.Sub(&zero, a)
}

// MulInt sets f = a*k for a small k and returns f. The product k*fieldC must
// stay below 2^64, which holds for every k below 2^36.
func (f *FieldVal) MulInt(a *FieldVal, k uint64) *FieldVal {
	var c uint64
	c, f.n[0] = bits.Mul64(a.n[0], k)
	c, f.n[1] = mulAdd(a.n[1], k, 0, c)
	c, f.n[2] = mulAdd(a.n[2], k, 0, c)
	c, f.n[3] = mulAdd(a.n[3], k, 0, c)
	c, f.n[4] = mulAdd(a.n[4], k, 0, c)
	c, f.n[5] = mulAdd(a.n[5], k, 0, c)
	foldCarry(&f.n, c)

	return f
}

// Double sets f = 2a and returns f.
func (f *FieldVal) Double(a *FieldVal) *FieldVal {
	return f.Add(a, a)
}

// Normalize brings f into the canonical range [0, p) and returns f.
func (f *FieldVal) Normalize() *FieldVal {
	// f >= p exactly when f + fieldC carries out of 2^384, and then the
	// low limbs of that sum are f - p.
	var t [6]uint64
	var c uint64
	t[0], c = bits.Add64(f.n[0], fieldC, 0)
	t[1], c = bits.Add64(f.n[1], 0, c)
	t[2], c = bits.Add64(f.n[2], 0, c)
	t[3], c = bits.Add64(f.n[3], 0, c)
	t[4], c = bits.Add64(f.n[4], 0, c)
	t[5], c = bits.Add64(f.n[5], 0, c)

	mask := -c
	for i := range f.n {
		f.n[i] ^= mask & (f.n[i] ^ t[i])
	}

	return f
}

// IsZero reports whether f is zero modulo p.
func (f *FieldVal) IsZero() bool {
	t := *f
	t.Normalize()

	return t.n[0]|t.n[1]|t.n[2]|t.n[3]|t.n[4]|t.n[5] == 0
}

// Equal reports whether f and a are equal modulo p.
func (f *FieldVal) Equal(a *FieldVal) bool {
	var t FieldVal
	return t.Sub(f, a).IsZero()
}

// IsOdd reports whether the canonical representative of f is odd.
func (f *FieldVal) IsOdd() bool {
	t := *f
	t.Normalize()

	return t.n[0]&1 == 1
}

// SetInt sets f to a small integer and returns f.
func (f *FieldVal) SetInt(v uint64) *FieldVal {
	f.n = [6]uint64{v}
	return f
}

// SetBytes sets f to the 48-byte big-endian integer b, reduced modulo p, and
// returns f. It reports whether b was already below p.
func (f *FieldVal) SetBytes(b *[48]byte) (*FieldVal, bool) {
	for i := 0; i < 6; i++ {
		f.n[i] = binary.BigEndian.Uint64(b[40-8*i:])
	}
	before := f.n
	f.Normalize()

	return f, before == f.n
}

// Bytes returns the canonical 48-byte big-endian encoding of f.
func (f *FieldVal) Bytes() [48]byte {
	t := *f
	t.Normalize()

	var b [48]byte
	for i := 0; i < 6; i++ {
		binary.BigEndian.PutUint64(b[40-8*i:], t.n[i])
	}

	return b
}

// pow2_356m1 sets f = a^(2^356 - 1), the run of one bits that leads both the
// inversion and the square root exponents. The chain builds runs of 1, 2, 3,
// 6, 12, 24, 48, 96 and 192 ones and joins 192+96+48+12+6+2 = 356.
func (f *FieldVal) pow2_356m1(a *FieldVal) *FieldVal {
	var x2, x3, x6, x12, x24, x48, x96, x192, t FieldVal

	x2.Square(a).Mul(&x2, a)
	x3.Square(&x2).Mul(&x3, a)
	x6.squareN(&x3, 3).Mul(&x6, &x3)
	x12.squareN(&x6, 6).Mul(&x12, &x6)
	x24.squareN(&x12, 12).Mul(&x24, &x12)
	x48.squareN(&x24, 24).Mul(&x48, &x24)
	x96.squareN(&x48, 48).Mul(&x96, &x48)
	x192.squareN(&x96, 96).Mul(&x192, &x96)

	t.squareN(&x192, 96).Mul(&t, &x96)
	t.squareN(&t, 48).Mul(&t, &x48)
	t.squareN(&t, 12).Mul(&t, &x12)
	t.squareN(&t, 6).Mul(&t, &x6)
	t.squareN(&t, 2).Mul(&t, &x2)
	*f = t

	return f
}

// powTail sets f = f^(2^nbits) * a^tail by square-and-multiply over the low
// bits of a public exponent.
func (f *FieldVal) powTail(a *FieldVal, tail uint32, nbits int) *FieldVal {
	for i := nbits - 1; i >= 0; i-- {
		f.Square(f)
		if tail>>uint(i)&1 == 1 {
			f.Mul(f, a)
		}
	}

	return f
}

// Inverse sets f = 1/a and returns f, using Fermat's little theorem. The
// exponent is p - 2 = (2^356 - 1)*2^28 + 0x29506fd. The inverse of zero is
// zero.
func (f *FieldVal) Inverse(a *FieldVal) *FieldVal {
	base := *a
	return f.pow2_356m1(&base).powTail(&base, 0x29506fd, 28)
}

// Sqrt sets f to a square root of a and returns f. It reports false, leaving
// f unspecified, when a is not a square. Since p = 3 mod 4, the candidate
// root is a^((p+1)/4), and (p+1)/4 = (2^356 - 1)*2^26 + 0xa541c0.
func (f *FieldVal) Sqrt(a *FieldVal) (*FieldVal, bool) {
	base := *a
	f.pow2_356m1(&base).powTail(&base, 0xa541c0, 26)

	var chk FieldVal
	return f, chk.Square(f).Equal(&base)
}
