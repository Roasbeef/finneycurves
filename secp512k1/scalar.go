package secp512k1

import (
	"encoding/binary"
	"math/bits"
)

// Scalar is an integer modulo the group order n, stored as eight 64-bit limbs
// in little-endian order. Unlike a FieldVal it is always fully reduced.
type Scalar struct {
	n [8]uint64
}

var (
	// scalarN is the group order.
	scalarN = [8]uint64{
		0x86d52c874fa9b077, 0x7602d68aa9a8c119, 0xffe2f922d0c8587e,
		0xdd2794cdfcf7475f, 0xfffffffffffffffe, 0xffffffffffffffff,
		0xffffffffffffffff, 0xffffffffffffffff,
	}

	// scalarD is 2^512 - n. It has 257 bits, so it takes five limbs, and
	// 2^512 = scalarD mod n lets a wide value fold down by almost four
	// limbs per round, the way libsecp256k1 reduces a 512-bit product with
	// its 129-bit complement.
	scalarD = [5]uint64{
		0x792ad378b0564f89, 0x89fd297556573ee6, 0x001d06dd2f37a781,
		0x22d86b320308b8a0, 1,
	}

	// scalarHalfN is (n - 1)/2, the largest scalar that counts as low.
	scalarHalfN = [8]uint64{
		0xc36a9643a7d4d83b, 0x3b016b4554d4608c, 0xfff17c9168642c3f,
		0x6e93ca66fe7ba3af, 0xffffffffffffffff, 0xffffffffffffffff,
		0xffffffffffffffff, 0x7fffffffffffffff,
	}
)

// addD sets r = a + m*scalarD over eight limbs and returns the carry out.
func addD(r, a *[8]uint64, m uint64) uint64 {
	var c uint64
	c, r[0] = mulAdd(m, scalarD[0], a[0], 0)
	c, r[1] = mulAdd(m, scalarD[1], a[1], c)
	c, r[2] = mulAdd(m, scalarD[2], a[2], c)
	c, r[3] = mulAdd(m, scalarD[3], a[3], c)
	c, r[4] = mulAdd(m, scalarD[4], a[4], c)
	r[5], c = bits.Add64(a[5], c, 0)
	r[6], c = bits.Add64(a[6], 0, c)
	r[7], c = bits.Add64(a[7], 0, c)

	return c
}

// reduceOnce subtracts n from the 513-bit value (top, s) when it is at least
// n. The input must be below 2n.
func (s *Scalar) reduceOnce(top uint64) {
	// s - n = s + scalarD - 2^512. The subtraction applies when the sum
	// carries out, or when the value already had its 513th bit set.
	var t [8]uint64
	c := addD(&t, &s.n, 1)

	mask := -(c | top)
	for i := range s.n {
		s.n[i] ^= mask & (s.n[i] ^ t[i])
	}
}

// reduceWide sets s to the 1024-bit value t modulo n.
//
// Write D for scalarD, which is below 1.14*2^256. Every round replaces a
// value lo + 2^512*hi by lo + hi*D, which is the same modulo n.
func (s *Scalar) reduceWide(t *[16]uint64) {
	// Round one: fold the top eight limbs. With hi below 2^512 the result
	// is below 2^512*(1 + D), which fits thirteen limbs, and its part
	// above 2^512 is at most D.
	var a [13]uint64
	copy(a[:8], t[:8])
	for i := 0; i < 8; i++ {
		var c uint64
		c, a[i] = mulAdd(t[8+i], scalarD[0], a[i], 0)
		c, a[i+1] = mulAdd(t[8+i], scalarD[1], a[i+1], c)
		c, a[i+2] = mulAdd(t[8+i], scalarD[2], a[i+2], c)
		c, a[i+3] = mulAdd(t[8+i], scalarD[3], a[i+3], c)
		c, a[i+4] = mulAdd(t[8+i], scalarD[4], a[i+4], c)
		for j := i + 5; j < 13; j++ {
			a[j], c = bits.Add64(a[j], c, 0)
		}
	}

	// Round two: fold the top five limbs, which hold a value of at most D.
	// The result is below 2^512 + D^2, and D^2 is below 1.3*2^512, so the
	// ninth limb is at most 2.
	var b [9]uint64
	copy(b[:8], a[:8])
	for i := 0; i < 5; i++ {
		var c uint64
		c, b[i] = mulAdd(a[8+i], scalarD[0], b[i], 0)
		c, b[i+1] = mulAdd(a[8+i], scalarD[1], b[i+1], c)
		c, b[i+2] = mulAdd(a[8+i], scalarD[2], b[i+2], c)
		c, b[i+3] = mulAdd(a[8+i], scalarD[3], b[i+3], c)
		c, b[i+4] = mulAdd(a[8+i], scalarD[4], b[i+4], c)
		for j := i + 5; j < 9; j++ {
			b[j], c = bits.Add64(b[j], c, 0)
		}
	}

	// Round three: fold the small ninth limb. The sum is below 2^512 +
	// 2*D, so this can carry out once.
	var lo [8]uint64
	copy(lo[:], b[:8])
	c := addD(&s.n, &lo, b[8])

	// Round four: a carry leaves the low limbs below 2*D, so folding it
	// gives a value below 3*D, which is below 2^259 and cannot carry
	// again. Without a carry this adds zero.
	lo = s.n
	addD(&s.n, &lo, c)

	// The value is now below 2^512, which is below 2n, so one conditional
	// subtraction fully reduces it.
	s.reduceOnce(0)
}

// Mul sets s = a*b mod n and returns s.
func (s *Scalar) Mul(a, b *Scalar) *Scalar {
	var t [16]uint64
	mul8(&t, &a.n, &b.n)
	s.reduceWide(&t)

	return s
}

// Square sets s = a^2 mod n and returns s.
func (s *Scalar) Square(a *Scalar) *Scalar {
	var t [16]uint64
	sqr8(&t, &a.n)
	s.reduceWide(&t)

	return s
}

// Add sets s = a + b mod n and returns s.
func (s *Scalar) Add(a, b *Scalar) *Scalar {
	var c uint64
	s.n[0], c = bits.Add64(a.n[0], b.n[0], 0)
	s.n[1], c = bits.Add64(a.n[1], b.n[1], c)
	s.n[2], c = bits.Add64(a.n[2], b.n[2], c)
	s.n[3], c = bits.Add64(a.n[3], b.n[3], c)
	s.n[4], c = bits.Add64(a.n[4], b.n[4], c)
	s.n[5], c = bits.Add64(a.n[5], b.n[5], c)
	s.n[6], c = bits.Add64(a.n[6], b.n[6], c)
	s.n[7], c = bits.Add64(a.n[7], b.n[7], c)
	s.reduceOnce(c)

	return s
}

// Negate sets s = -a mod n and returns s.
func (s *Scalar) Negate(a *Scalar) *Scalar {
	nonzero := a.n[0] | a.n[1] | a.n[2] | a.n[3] | a.n[4] | a.n[5] |
		a.n[6] | a.n[7]
	mask := -((nonzero | -nonzero) >> 63)

	var bw uint64
	var t [8]uint64
	for i := range t {
		t[i], bw = bits.Sub64(scalarN[i], a.n[i], bw)
	}
	for i := range t {
		s.n[i] = t[i] & mask
	}

	return s
}

// Sub sets s = a - b mod n and returns s.
func (s *Scalar) Sub(a, b *Scalar) *Scalar {
	var nb Scalar
	return s.Add(a, nb.Negate(b))
}

// IsZero reports whether s is zero.
func (s *Scalar) IsZero() bool {
	return s.n[0]|s.n[1]|s.n[2]|s.n[3]|s.n[4]|s.n[5]|s.n[6]|s.n[7] == 0
}

// Equal reports whether s and a are the same scalar.
func (s *Scalar) Equal(a *Scalar) bool {
	return s.n == a.n
}

// IsHigh reports whether s exceeds (n - 1)/2.
func (s *Scalar) IsHigh() bool {
	var bw uint64
	for i := range s.n {
		_, bw = bits.Sub64(scalarHalfN[i], s.n[i], bw)
	}

	return bw == 1
}

// SetInt sets s to a small integer and returns s.
func (s *Scalar) SetInt(v uint64) *Scalar {
	s.n = [8]uint64{v}
	return s
}

// SetBytes sets s to the 64-byte big-endian integer b reduced modulo n, and
// returns s. It reports whether b was already below n.
func (s *Scalar) SetBytes(b *[64]byte) (*Scalar, bool) {
	for i := 0; i < 8; i++ {
		s.n[i] = binary.BigEndian.Uint64(b[56-8*i:])
	}
	before := s.n
	s.reduceOnce(0)

	return s, before == s.n
}

// Bytes returns the 64-byte big-endian encoding of s.
func (s *Scalar) Bytes() [64]byte {
	var b [64]byte
	for i := 0; i < 8; i++ {
		binary.BigEndian.PutUint64(b[56-8*i:], s.n[i])
	}

	return b
}

// Inverse sets s = 1/a and returns s, with a sequence of operations that
// doesn't depend on a. It uses the constant-time safegcd in modinv.go. The
// inverse of zero is zero.
func (s *Scalar) Inverse(a *Scalar) *Scalar {
	t := *a
	modInv(&t.n, &scalarModInfo)
	*s = t

	return s
}

// inverseFermat sets s = a^(n-2) and returns s, with a fixed 4-bit window
// over the public exponent. It is kept as an independent check on the safegcd
// inverses.
func (s *Scalar) inverseFermat(a *Scalar) *Scalar {
	var table [16]Scalar
	table[0].SetInt(1)
	table[1] = *a
	for i := 2; i < 16; i++ {
		table[i].Mul(&table[i-1], a)
	}

	// n - 2 only changes the low limb of n.
	exp := scalarN
	exp[0] -= 2

	var r Scalar
	r.SetInt(1)
	for i := 127; i >= 0; i-- {
		r.Square(&r)
		r.Square(&r)
		r.Square(&r)
		r.Square(&r)
		if d := exp[i/16] >> (uint(i%16) * 4) & 0xf; d != 0 {
			r.Mul(&r, &table[d])
		}
	}
	*s = r

	return s
}

// bitLen returns the number of significant bits in s.
func (s *Scalar) bitLen() int {
	for i := 7; i >= 0; i-- {
		if s.n[i] != 0 {
			return i*64 + bits.Len64(s.n[i])
		}
	}

	return 0
}
