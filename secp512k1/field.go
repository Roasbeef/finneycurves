package secp512k1

import (
	"encoding/binary"
	"math/bits"
)

// fieldC is the constant in the field prime p = 2^512 - fieldC. Since 2^512
// = fieldC mod p, a 1024-bit product lo + 2^512*hi reduces to lo + fieldC*hi
// with eight single-word multiplications. The constant has 29 bits, so the
// carry out of that fold is below 2^30 and a second, one-limb fold finishes
// the reduction.
const fieldC = 314258493

// FieldVal is an element of the field of integers modulo p = 2^512 -
// 314258493, stored as eight 64-bit limbs in little-endian order.
//
// The layout is the one the 384-bit package uses, two limbs wider. Go exposes
// add-with-carry and the full 64x64 product through math/bits, and the
// compiler turns both into single instructions, so saturated limbs are the
// better fit: a multiplication is 64 word products, where nine 57-bit limbs
// would take 81.
//
// A FieldVal is weakly reduced. Every operation returns a value in [0, 2^512),
// which may exceed p by less than fieldC. Normalize brings it into [0, p).
// Operations accept weakly reduced inputs, so normalization is only needed
// before comparing or serializing.
type FieldVal struct {
	n [8]uint64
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

// mul8 sets t to the 1024-bit product a*b.
//
// Each row a[i]*b is added in two carry chains, one for the low words of the
// eight products and one for the high words. A chain of plain add-with-carry
// steps compiles to consecutive ADCS instructions, where the textbook
// multiply-accumulate step needs two separate carries per product.
func mul8(t *[16]uint64, a, b *[8]uint64) {
	b0, b1, b2, b3, b4, b5, b6, b7 := b[0], b[1], b[2], b[3], b[4], b[5],
		b[6], b[7]

	var t0, t1, t2, t3, t4, t5, t6, t7, c, d uint64
	{
		ai := a[0]
		h0, l0 := bits.Mul64(ai, b0)
		h1, l1 := bits.Mul64(ai, b1)
		h2, l2 := bits.Mul64(ai, b2)
		h3, l3 := bits.Mul64(ai, b3)
		h4, l4 := bits.Mul64(ai, b4)
		h5, l5 := bits.Mul64(ai, b5)
		h6, l6 := bits.Mul64(ai, b6)
		h7, l7 := bits.Mul64(ai, b7)

		t[0] = l0
		t0, c = bits.Add64(l1, h0, 0)
		t1, c = bits.Add64(l2, h1, c)
		t2, c = bits.Add64(l3, h2, c)
		t3, c = bits.Add64(l4, h3, c)
		t4, c = bits.Add64(l5, h4, c)
		t5, c = bits.Add64(l6, h5, c)
		t6, c = bits.Add64(l7, h6, c)
		t7 = h7 + c
	}

	// t0..t7 hold the eight words of the running sum above t[i-1].
	for i := 1; i < 8; i++ {
		ai := a[i]
		h0, l0 := bits.Mul64(ai, b0)
		h1, l1 := bits.Mul64(ai, b1)
		h2, l2 := bits.Mul64(ai, b2)
		h3, l3 := bits.Mul64(ai, b3)
		h4, l4 := bits.Mul64(ai, b4)
		h5, l5 := bits.Mul64(ai, b5)
		h6, l6 := bits.Mul64(ai, b6)
		h7, l7 := bits.Mul64(ai, b7)

		t0, c = bits.Add64(t0, l0, 0)
		t1, c = bits.Add64(t1, l1, c)
		t2, c = bits.Add64(t2, l2, c)
		t3, c = bits.Add64(t3, l3, c)
		t4, c = bits.Add64(t4, l4, c)
		t5, c = bits.Add64(t5, l5, c)
		t6, c = bits.Add64(t6, l6, c)
		t7, c = bits.Add64(t7, l7, c)
		t[i] = t0

		// The row sum fits in nine words, so the top word h7 + c + d
		// cannot overflow.
		t0, d = bits.Add64(t1, h0, 0)
		t1, d = bits.Add64(t2, h1, d)
		t2, d = bits.Add64(t3, h2, d)
		t3, d = bits.Add64(t4, h3, d)
		t4, d = bits.Add64(t5, h4, d)
		t5, d = bits.Add64(t6, h5, d)
		t6, d = bits.Add64(t7, h6, d)
		t7 = h7 + c + d
	}
	t[8], t[9], t[10], t[11], t[12], t[13], t[14], t[15] = t0, t1, t2, t3,
		t4, t5, t6, t7
}

// sqr8 sets t to the 1024-bit square a*a. It computes the 28 products
// a[i]*a[j] with i < j once, doubles them, and adds the eight squares a[i]^2,
// for 36 word products instead of 64. The cross products use the same two
// carry chains per row as mul8.
//
// The rows a[0..i] of cross products sum to less than 2^(64*(i+9)), because
// they are some of the terms of (a mod 2^(64*(i+1)))*a. So the new top word
// each row creates, h7 + c + d, cannot overflow.
func sqr8(t *[16]uint64, a *[8]uint64) {
	a0, a1, a2, a3, a4, a5, a6, a7 := a[0], a[1], a[2], a[3], a[4], a[5],
		a[6], a[7]

	var c, d uint64

	// Row 0: a0 * (a1..a7) lands in words 1..8.
	h1, l1 := bits.Mul64(a0, a1)
	h2, l2 := bits.Mul64(a0, a2)
	h3, l3 := bits.Mul64(a0, a3)
	h4, l4 := bits.Mul64(a0, a4)
	h5, l5 := bits.Mul64(a0, a5)
	h6, l6 := bits.Mul64(a0, a6)
	h7, l7 := bits.Mul64(a0, a7)
	u1 := l1
	u2, c := bits.Add64(l2, h1, 0)
	u3, c := bits.Add64(l3, h2, c)
	u4, c := bits.Add64(l4, h3, c)
	u5, c := bits.Add64(l5, h4, c)
	u6, c := bits.Add64(l6, h5, c)
	u7, c := bits.Add64(l7, h6, c)
	u8 := h7 + c

	// Row 1: a1 * (a2..a7) lands in words 3..9.
	h2, l2 = bits.Mul64(a1, a2)
	h3, l3 = bits.Mul64(a1, a3)
	h4, l4 = bits.Mul64(a1, a4)
	h5, l5 = bits.Mul64(a1, a5)
	h6, l6 = bits.Mul64(a1, a6)
	h7, l7 = bits.Mul64(a1, a7)
	u3, c = bits.Add64(u3, l2, 0)
	u4, c = bits.Add64(u4, l3, c)
	u5, c = bits.Add64(u5, l4, c)
	u6, c = bits.Add64(u6, l5, c)
	u7, c = bits.Add64(u7, l6, c)
	u8, c = bits.Add64(u8, l7, c)
	u4, d = bits.Add64(u4, h2, 0)
	u5, d = bits.Add64(u5, h3, d)
	u6, d = bits.Add64(u6, h4, d)
	u7, d = bits.Add64(u7, h5, d)
	u8, d = bits.Add64(u8, h6, d)
	u9 := h7 + c + d

	// Row 2: a2 * (a3..a7) lands in words 5..10.
	h3, l3 = bits.Mul64(a2, a3)
	h4, l4 = bits.Mul64(a2, a4)
	h5, l5 = bits.Mul64(a2, a5)
	h6, l6 = bits.Mul64(a2, a6)
	h7, l7 = bits.Mul64(a2, a7)
	u5, c = bits.Add64(u5, l3, 0)
	u6, c = bits.Add64(u6, l4, c)
	u7, c = bits.Add64(u7, l5, c)
	u8, c = bits.Add64(u8, l6, c)
	u9, c = bits.Add64(u9, l7, c)
	u6, d = bits.Add64(u6, h3, 0)
	u7, d = bits.Add64(u7, h4, d)
	u8, d = bits.Add64(u8, h5, d)
	u9, d = bits.Add64(u9, h6, d)
	u10 := h7 + c + d

	// Row 3: a3 * (a4..a7) lands in words 7..11.
	h4, l4 = bits.Mul64(a3, a4)
	h5, l5 = bits.Mul64(a3, a5)
	h6, l6 = bits.Mul64(a3, a6)
	h7, l7 = bits.Mul64(a3, a7)
	u7, c = bits.Add64(u7, l4, 0)
	u8, c = bits.Add64(u8, l5, c)
	u9, c = bits.Add64(u9, l6, c)
	u10, c = bits.Add64(u10, l7, c)
	u8, d = bits.Add64(u8, h4, 0)
	u9, d = bits.Add64(u9, h5, d)
	u10, d = bits.Add64(u10, h6, d)
	u11 := h7 + c + d

	// Row 4: a4 * (a5..a7) lands in words 9..12.
	h5, l5 = bits.Mul64(a4, a5)
	h6, l6 = bits.Mul64(a4, a6)
	h7, l7 = bits.Mul64(a4, a7)
	u9, c = bits.Add64(u9, l5, 0)
	u10, c = bits.Add64(u10, l6, c)
	u11, c = bits.Add64(u11, l7, c)
	u10, d = bits.Add64(u10, h5, 0)
	u11, d = bits.Add64(u11, h6, d)
	u12 := h7 + c + d

	// Row 5: a5 * (a6, a7) lands in words 11..13.
	h6, l6 = bits.Mul64(a5, a6)
	h7, l7 = bits.Mul64(a5, a7)
	u11, c = bits.Add64(u11, l6, 0)
	u12, c = bits.Add64(u12, l7, c)
	u12, d = bits.Add64(u12, h6, 0)
	u13 := h7 + c + d

	// Row 6: a6 * a7 lands in words 13..14.
	h7, l7 = bits.Mul64(a6, a7)
	u13, c = bits.Add64(u13, l7, 0)
	u14 := h7 + c

	// Double the cross terms. Shifts keep the fifteen words independent of
	// each other, where an add chain would put a carry through all of them.
	u15 := u14 >> 63
	u14 = u14<<1 | u13>>63
	u13 = u13<<1 | u12>>63
	u12 = u12<<1 | u11>>63
	u11 = u11<<1 | u10>>63
	u10 = u10<<1 | u9>>63
	u9 = u9<<1 | u8>>63
	u8 = u8<<1 | u7>>63
	u7 = u7<<1 | u6>>63
	u6 = u6<<1 | u5>>63
	u5 = u5<<1 | u4>>63
	u4 = u4<<1 | u3>>63
	u3 = u3<<1 | u2>>63
	u2 = u2<<1 | u1>>63
	u1 <<= 1

	// Add the squares on the diagonal.
	s0h, s0l := bits.Mul64(a0, a0)
	s1h, s1l := bits.Mul64(a1, a1)
	s2h, s2l := bits.Mul64(a2, a2)
	s3h, s3l := bits.Mul64(a3, a3)
	s4h, s4l := bits.Mul64(a4, a4)
	s5h, s5l := bits.Mul64(a5, a5)
	s6h, s6l := bits.Mul64(a6, a6)
	s7h, s7l := bits.Mul64(a7, a7)

	t[0] = s0l
	t[1], c = bits.Add64(u1, s0h, 0)
	t[2], c = bits.Add64(u2, s1l, c)
	t[3], c = bits.Add64(u3, s1h, c)
	t[4], c = bits.Add64(u4, s2l, c)
	t[5], c = bits.Add64(u5, s2h, c)
	t[6], c = bits.Add64(u6, s3l, c)
	t[7], c = bits.Add64(u7, s3h, c)
	t[8], c = bits.Add64(u8, s4l, c)
	t[9], c = bits.Add64(u9, s4h, c)
	t[10], c = bits.Add64(u10, s5l, c)
	t[11], c = bits.Add64(u11, s5h, c)
	t[12], c = bits.Add64(u12, s6l, c)
	t[13], c = bits.Add64(u13, s6h, c)
	t[14], c = bits.Add64(u14, s7l, c)
	t[15], _ = bits.Add64(u15, s7h, c)
}

// fieldSqr sets r = a^2 mod p, weakly reduced. It is sqr8 followed by reduce,
// written as one function so that the product words don't go through memory
// between the two steps.
func fieldSqr(r, a *[8]uint64) {
	a0, a1, a2, a3, a4, a5, a6, a7 := a[0], a[1], a[2], a[3], a[4], a[5],
		a[6], a[7]

	var c, d uint64

	// Row 0: a0 * (a1..a7) lands in words 1..8.
	h1, l1 := bits.Mul64(a0, a1)
	h2, l2 := bits.Mul64(a0, a2)
	h3, l3 := bits.Mul64(a0, a3)
	h4, l4 := bits.Mul64(a0, a4)
	h5, l5 := bits.Mul64(a0, a5)
	h6, l6 := bits.Mul64(a0, a6)
	h7, l7 := bits.Mul64(a0, a7)
	u1 := l1
	u2, c := bits.Add64(l2, h1, 0)
	u3, c := bits.Add64(l3, h2, c)
	u4, c := bits.Add64(l4, h3, c)
	u5, c := bits.Add64(l5, h4, c)
	u6, c := bits.Add64(l6, h5, c)
	u7, c := bits.Add64(l7, h6, c)
	u8 := h7 + c

	// Row 1: a1 * (a2..a7) lands in words 3..9.
	h2, l2 = bits.Mul64(a1, a2)
	h3, l3 = bits.Mul64(a1, a3)
	h4, l4 = bits.Mul64(a1, a4)
	h5, l5 = bits.Mul64(a1, a5)
	h6, l6 = bits.Mul64(a1, a6)
	h7, l7 = bits.Mul64(a1, a7)
	u3, c = bits.Add64(u3, l2, 0)
	u4, c = bits.Add64(u4, l3, c)
	u5, c = bits.Add64(u5, l4, c)
	u6, c = bits.Add64(u6, l5, c)
	u7, c = bits.Add64(u7, l6, c)
	u8, c = bits.Add64(u8, l7, c)
	u4, d = bits.Add64(u4, h2, 0)
	u5, d = bits.Add64(u5, h3, d)
	u6, d = bits.Add64(u6, h4, d)
	u7, d = bits.Add64(u7, h5, d)
	u8, d = bits.Add64(u8, h6, d)
	u9 := h7 + c + d

	// Row 2: a2 * (a3..a7) lands in words 5..10.
	h3, l3 = bits.Mul64(a2, a3)
	h4, l4 = bits.Mul64(a2, a4)
	h5, l5 = bits.Mul64(a2, a5)
	h6, l6 = bits.Mul64(a2, a6)
	h7, l7 = bits.Mul64(a2, a7)
	u5, c = bits.Add64(u5, l3, 0)
	u6, c = bits.Add64(u6, l4, c)
	u7, c = bits.Add64(u7, l5, c)
	u8, c = bits.Add64(u8, l6, c)
	u9, c = bits.Add64(u9, l7, c)
	u6, d = bits.Add64(u6, h3, 0)
	u7, d = bits.Add64(u7, h4, d)
	u8, d = bits.Add64(u8, h5, d)
	u9, d = bits.Add64(u9, h6, d)
	u10 := h7 + c + d

	// Row 3: a3 * (a4..a7) lands in words 7..11.
	h4, l4 = bits.Mul64(a3, a4)
	h5, l5 = bits.Mul64(a3, a5)
	h6, l6 = bits.Mul64(a3, a6)
	h7, l7 = bits.Mul64(a3, a7)
	u7, c = bits.Add64(u7, l4, 0)
	u8, c = bits.Add64(u8, l5, c)
	u9, c = bits.Add64(u9, l6, c)
	u10, c = bits.Add64(u10, l7, c)
	u8, d = bits.Add64(u8, h4, 0)
	u9, d = bits.Add64(u9, h5, d)
	u10, d = bits.Add64(u10, h6, d)
	u11 := h7 + c + d

	// Row 4: a4 * (a5..a7) lands in words 9..12.
	h5, l5 = bits.Mul64(a4, a5)
	h6, l6 = bits.Mul64(a4, a6)
	h7, l7 = bits.Mul64(a4, a7)
	u9, c = bits.Add64(u9, l5, 0)
	u10, c = bits.Add64(u10, l6, c)
	u11, c = bits.Add64(u11, l7, c)
	u10, d = bits.Add64(u10, h5, 0)
	u11, d = bits.Add64(u11, h6, d)
	u12 := h7 + c + d

	// Row 5: a5 * (a6, a7) lands in words 11..13.
	h6, l6 = bits.Mul64(a5, a6)
	h7, l7 = bits.Mul64(a5, a7)
	u11, c = bits.Add64(u11, l6, 0)
	u12, c = bits.Add64(u12, l7, c)
	u12, d = bits.Add64(u12, h6, 0)
	u13 := h7 + c + d

	// Row 6: a6 * a7 lands in words 13..14.
	h7, l7 = bits.Mul64(a6, a7)
	u13, c = bits.Add64(u13, l7, 0)
	u14 := h7 + c

	// Double the cross terms. Shifts keep the fifteen words independent of
	// each other, where an add chain would put a carry through all of them.
	u15 := u14 >> 63
	u14 = u14<<1 | u13>>63
	u13 = u13<<1 | u12>>63
	u12 = u12<<1 | u11>>63
	u11 = u11<<1 | u10>>63
	u10 = u10<<1 | u9>>63
	u9 = u9<<1 | u8>>63
	u8 = u8<<1 | u7>>63
	u7 = u7<<1 | u6>>63
	u6 = u6<<1 | u5>>63
	u5 = u5<<1 | u4>>63
	u4 = u4<<1 | u3>>63
	u3 = u3<<1 | u2>>63
	u2 = u2<<1 | u1>>63
	u1 <<= 1

	// Add the squares on the diagonal.
	s0h, s0l := bits.Mul64(a0, a0)
	s1h, s1l := bits.Mul64(a1, a1)
	s2h, s2l := bits.Mul64(a2, a2)
	s3h, s3l := bits.Mul64(a3, a3)
	s4h, s4l := bits.Mul64(a4, a4)
	s5h, s5l := bits.Mul64(a5, a5)
	s6h, s6l := bits.Mul64(a6, a6)
	s7h, s7l := bits.Mul64(a7, a7)

	p0 := s0l
	p1, c := bits.Add64(u1, s0h, 0)
	p2, c := bits.Add64(u2, s1l, c)
	p3, c := bits.Add64(u3, s1h, c)
	p4, c := bits.Add64(u4, s2l, c)
	p5, c := bits.Add64(u5, s2h, c)
	p6, c := bits.Add64(u6, s3l, c)
	p7, c := bits.Add64(u7, s3h, c)
	p8, c := bits.Add64(u8, s4l, c)
	p9, c := bits.Add64(u9, s4h, c)
	p10, c := bits.Add64(u10, s5l, c)
	p11, c := bits.Add64(u11, s5h, c)
	p12, c := bits.Add64(u12, s6l, c)
	p13, c := bits.Add64(u13, s6h, c)
	p14, c := bits.Add64(u14, s7l, c)
	p15, _ := bits.Add64(u15, s7h, c)

	// Fold the high half down: r = lo + fieldC*hi, again as two carry
	// chains. Each high word of a product by fieldC is below 2^29, so the
	// overflow is below 2^30 and one more single-word fold finishes.
	h0, l0 := bits.Mul64(p8, fieldC)
	h1, l1 = bits.Mul64(p9, fieldC)
	h2, l2 = bits.Mul64(p10, fieldC)
	h3, l3 = bits.Mul64(p11, fieldC)
	h4, l4 = bits.Mul64(p12, fieldC)
	h5, l5 = bits.Mul64(p13, fieldC)
	h6, l6 = bits.Mul64(p14, fieldC)
	h7, l7 = bits.Mul64(p15, fieldC)

	p0, c = bits.Add64(p0, l0, 0)
	p1, c = bits.Add64(p1, l1, c)
	p2, c = bits.Add64(p2, l2, c)
	p3, c = bits.Add64(p3, l3, c)
	p4, c = bits.Add64(p4, l4, c)
	p5, c = bits.Add64(p5, l5, c)
	p6, c = bits.Add64(p6, l6, c)
	p7, c = bits.Add64(p7, l7, c)

	p1, d = bits.Add64(p1, h0, 0)
	p2, d = bits.Add64(p2, h1, d)
	p3, d = bits.Add64(p3, h2, d)
	p4, d = bits.Add64(p4, h3, d)
	p5, d = bits.Add64(p5, h4, d)
	p6, d = bits.Add64(p6, h5, d)
	p7, d = bits.Add64(p7, h6, d)
	c += h7 + d

	p0, c = bits.Add64(p0, c*fieldC, 0)
	p1, c = bits.Add64(p1, 0, c)
	p2, c = bits.Add64(p2, 0, c)
	p3, c = bits.Add64(p3, 0, c)
	p4, c = bits.Add64(p4, 0, c)
	p5, c = bits.Add64(p5, 0, c)
	p6, c = bits.Add64(p6, 0, c)
	p7, c = bits.Add64(p7, 0, c)

	// A carry here means the sum wrapped past 2^512, which leaves a value
	// below the amount just added. Adding fieldC once more cannot carry.
	p0 += c * fieldC

	r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7] = p0, p1, p2, p3, p4, p5,
		p6, p7
}

// reduce sets r to a weakly reduced representative of the 1024-bit value t.
func reduce(r *[8]uint64, t *[16]uint64) {
	// First fold: r = lo + fieldC*hi. The low and high words of the eight
	// products go in as two carry chains, as in mul8.
	h0, l0 := bits.Mul64(t[8], fieldC)
	h1, l1 := bits.Mul64(t[9], fieldC)
	h2, l2 := bits.Mul64(t[10], fieldC)
	h3, l3 := bits.Mul64(t[11], fieldC)
	h4, l4 := bits.Mul64(t[12], fieldC)
	h5, l5 := bits.Mul64(t[13], fieldC)
	h6, l6 := bits.Mul64(t[14], fieldC)
	h7, l7 := bits.Mul64(t[15], fieldC)

	var c, d uint64
	r0, c := bits.Add64(t[0], l0, 0)
	r1, c := bits.Add64(t[1], l1, c)
	r2, c := bits.Add64(t[2], l2, c)
	r3, c := bits.Add64(t[3], l3, c)
	r4, c := bits.Add64(t[4], l4, c)
	r5, c := bits.Add64(t[5], l5, c)
	r6, c := bits.Add64(t[6], l6, c)
	r7, c := bits.Add64(t[7], l7, c)

	r1, d = bits.Add64(r1, h0, 0)
	r2, d = bits.Add64(r2, h1, d)
	r3, d = bits.Add64(r3, h2, d)
	r4, d = bits.Add64(r4, h3, d)
	r5, d = bits.Add64(r5, h4, d)
	r6, d = bits.Add64(r6, h5, d)
	r7, d = bits.Add64(r7, h6, d)
	r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7] = r0, r1, r2, r3, r4, r5,
		r6, r7

	// Each high word is below fieldC, which is below 2^29, so the overflow
	// h7 + c + d is below 2^30.
	c += h7 + d

	// Second fold: c is below 2^30, so c*fieldC is below 2^59 and fits in
	// one word.
	foldCarry(r, c)
}

// foldCarry adds c*2^512 to r modulo p. It needs (c+1)*fieldC to be at most
// 2^64: the product c*fieldC has to fit a word, and the last step below needs
// room for one more fieldC. reduce passes a c below 2^30, and MulInt passes at
// most k-1 for a k with k*fieldC at most 2^64.
func foldCarry(r *[8]uint64, c uint64) {
	var cc uint64
	r[0], cc = bits.Add64(r[0], c*fieldC, 0)
	r[1], cc = bits.Add64(r[1], 0, cc)
	r[2], cc = bits.Add64(r[2], 0, cc)
	r[3], cc = bits.Add64(r[3], 0, cc)
	r[4], cc = bits.Add64(r[4], 0, cc)
	r[5], cc = bits.Add64(r[5], 0, cc)
	r[6], cc = bits.Add64(r[6], 0, cc)
	r[7], cc = bits.Add64(r[7], 0, cc)

	// A carry here means the sum wrapped past 2^512, which leaves a low
	// limb below c*fieldC. Adding fieldC once more cannot carry again.
	r[0] += cc * fieldC
}

// Mul sets f = a*b and returns f.
func (f *FieldVal) Mul(a, b *FieldVal) *FieldVal {
	// The product and the reduction are kept as two calls, as in the
	// 384-bit package, where fusing them the way fieldSqr does was measured
	// slower. That measurement was not repeated at this size.
	var t [16]uint64
	mul8(&t, &a.n, &b.n)
	reduce(&f.n, &t)

	return f
}

// Square sets f = a^2 and returns f.
func (f *FieldVal) Square(a *FieldVal) *FieldVal {
	fieldSqr(&f.n, &a.n)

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
	f.n[6], c = bits.Add64(a.n[6], b.n[6], c)
	f.n[7], c = bits.Add64(a.n[7], b.n[7], c)

	// This is foldCarry written out, since the call is not inlined and
	// addition is common enough for the call to show in profiles.
	f.n[0], c = bits.Add64(f.n[0], c*fieldC, 0)
	f.n[1], c = bits.Add64(f.n[1], 0, c)
	f.n[2], c = bits.Add64(f.n[2], 0, c)
	f.n[3], c = bits.Add64(f.n[3], 0, c)
	f.n[4], c = bits.Add64(f.n[4], 0, c)
	f.n[5], c = bits.Add64(f.n[5], 0, c)
	f.n[6], c = bits.Add64(f.n[6], 0, c)
	f.n[7], c = bits.Add64(f.n[7], 0, c)
	f.n[0] += c * fieldC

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
	f.n[6], bw = bits.Sub64(a.n[6], b.n[6], bw)
	f.n[7], bw = bits.Sub64(a.n[7], b.n[7], bw)

	// A borrow means the limbs hold a - b + 2^512, which is fieldC too
	// large modulo p.
	f.n[0], bw = bits.Sub64(f.n[0], bw*fieldC, 0)
	f.n[1], bw = bits.Sub64(f.n[1], 0, bw)
	f.n[2], bw = bits.Sub64(f.n[2], 0, bw)
	f.n[3], bw = bits.Sub64(f.n[3], 0, bw)
	f.n[4], bw = bits.Sub64(f.n[4], 0, bw)
	f.n[5], bw = bits.Sub64(f.n[5], 0, bw)
	f.n[6], bw = bits.Sub64(f.n[6], 0, bw)
	f.n[7], bw = bits.Sub64(f.n[7], 0, bw)

	// A second borrow leaves a value within fieldC of 2^512, so taking
	// fieldC off the low limb cannot borrow again.
	f.n[0] -= bw * fieldC

	return f
}

// Negate sets f = -a and returns f.
func (f *FieldVal) Negate(a *FieldVal) *FieldVal {
	var zero FieldVal
	return f.Sub(&zero, a)
}

// maxMulInt is the largest k that MulInt accepts, floor(2^64 / fieldC). It
// lies between 2^35 and 2^36.
const maxMulInt = (1 << 64) / fieldC

// MulInt sets f = a*k for a small k and returns f. The product k*fieldC must
// be at most 2^64, which holds for every k up to maxMulInt and so for every k
// up to 2^35.
func (f *FieldVal) MulInt(a *FieldVal, k uint64) *FieldVal {
	var c uint64
	c, f.n[0] = bits.Mul64(a.n[0], k)
	c, f.n[1] = mulAdd(a.n[1], k, 0, c)
	c, f.n[2] = mulAdd(a.n[2], k, 0, c)
	c, f.n[3] = mulAdd(a.n[3], k, 0, c)
	c, f.n[4] = mulAdd(a.n[4], k, 0, c)
	c, f.n[5] = mulAdd(a.n[5], k, 0, c)
	c, f.n[6] = mulAdd(a.n[6], k, 0, c)
	c, f.n[7] = mulAdd(a.n[7], k, 0, c)
	foldCarry(&f.n, c)

	return f
}

// Double sets f = 2a and returns f.
func (f *FieldVal) Double(a *FieldVal) *FieldVal {
	return f.Add(a, a)
}

// Normalize brings f into the canonical range [0, p) and returns f.
func (f *FieldVal) Normalize() *FieldVal {
	// f >= p exactly when f + fieldC carries out of 2^512, and then the
	// low limbs of that sum are f - p.
	var t [8]uint64
	var c uint64
	t[0], c = bits.Add64(f.n[0], fieldC, 0)
	t[1], c = bits.Add64(f.n[1], 0, c)
	t[2], c = bits.Add64(f.n[2], 0, c)
	t[3], c = bits.Add64(f.n[3], 0, c)
	t[4], c = bits.Add64(f.n[4], 0, c)
	t[5], c = bits.Add64(f.n[5], 0, c)
	t[6], c = bits.Add64(f.n[6], 0, c)
	t[7], c = bits.Add64(f.n[7], 0, c)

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

	return t.n[0]|t.n[1]|t.n[2]|t.n[3]|t.n[4]|t.n[5]|t.n[6]|t.n[7] == 0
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
	f.n = [8]uint64{v}
	return f
}

// SetBytes sets f to the 64-byte big-endian integer b, reduced modulo p, and
// returns f. It reports whether b was already below p.
func (f *FieldVal) SetBytes(b *[64]byte) (*FieldVal, bool) {
	for i := 0; i < 8; i++ {
		f.n[i] = binary.BigEndian.Uint64(b[56-8*i:])
	}
	before := f.n
	f.Normalize()

	return f, before == f.n
}

// Bytes returns the canonical 64-byte big-endian encoding of f.
func (f *FieldVal) Bytes() [64]byte {
	t := *f
	t.Normalize()

	var b [64]byte
	for i := 0; i < 8; i++ {
		binary.BigEndian.PutUint64(b[56-8*i:], t.n[i])
	}

	return b
}

// pow2_483m1 sets f = a^(2^483 - 1), the run of one bits that leads both the
// inversion and the square root exponents: p = 2^512 - fieldC has ones in
// bits 29 through 511 and a zero in bit 28. The chain builds runs of 1, 2, 3,
// 6, 12, 15, 30, 60, 120, 240 and 480 ones by doubling, with 15 = 12 + 3, and
// joins 480 + 3 = 483. It costs 482 squarings and 11 multiplications.
func (f *FieldVal) pow2_483m1(a *FieldVal) *FieldVal {
	var x2, x3, x6, x12, x15, x30, x60, x120, x240, t FieldVal

	x2.Square(a).Mul(&x2, a)
	x3.Square(&x2).Mul(&x3, a)
	x6.squareN(&x3, 3).Mul(&x6, &x3)
	x12.squareN(&x6, 6).Mul(&x12, &x6)
	x15.squareN(&x12, 3).Mul(&x15, &x3)
	x30.squareN(&x15, 15).Mul(&x30, &x15)
	x60.squareN(&x30, 30).Mul(&x60, &x30)
	x120.squareN(&x60, 60).Mul(&x120, &x60)
	x240.squareN(&x120, 120).Mul(&x240, &x120)

	t.squareN(&x240, 240).Mul(&t, &x240)
	t.squareN(&t, 3).Mul(&t, &x3)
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

// Inverse sets f = 1/a and returns f, with a sequence of operations that
// doesn't depend on a. It uses the constant-time safegcd in modinv.go. The
// inverse of zero is zero.
func (f *FieldVal) Inverse(a *FieldVal) *FieldVal {
	t := *a
	t.Normalize()
	modInv(&t.n, &fieldModInfo)
	*f = t

	return f
}

// Both exponent decompositions below are re-derived by TestFieldExponents.
const (
	// invTail holds the low 29 bits of p - 2.
	invTail = 0xd44cbc1

	// sqrtTail holds the low 27 bits of (p + 1)/4.
	sqrtTail = 0x35132f1
)

// inverseFermat sets f = 1/a and returns f, using Fermat's little theorem.
// The exponent is p - 2 = (2^483 - 1)*2^29 + 0xd44cbc1. It is kept as an
// independent check on the safegcd inverses.
func (f *FieldVal) inverseFermat(a *FieldVal) *FieldVal {
	base := *a
	return f.pow2_483m1(&base).powTail(&base, invTail, 29)
}

// Sqrt sets f to a square root of a and returns f. It reports false, leaving
// f unspecified, when a is not a square. Since p = 3 mod 4, the candidate
// root is a^((p+1)/4), and (p+1)/4 = (2^483 - 1)*2^27 + 0x35132f1.
func (f *FieldVal) Sqrt(a *FieldVal) (*FieldVal, bool) {
	base := *a
	f.pow2_483m1(&base).powTail(&base, sqrtTail, 27)

	var chk FieldVal
	return f, chk.Square(f).Equal(&base)
}
