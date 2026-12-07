package secp512k1

import (
	"math/big"
	"math/rand"
	"testing"

	"github.com/roasbeef/finneycurves/curvesearch"
)

var (
	bigP = new(big.Int).Sub(
		new(big.Int).Lsh(big.NewInt(1), 512), big.NewInt(fieldC),
	)
	bigN, _ = new(big.Int).SetString("ffffffffffffffffffffffffffffffffffff"+
		"fffffffffffffffffffffffffffedd2794cdfcf7475fffe2f922d0c8587e7602d6"+
		"8aa9a8c11986d52c874fa9b077", 16)
	oracle = &curvesearch.Curve{P: bigP, B: big.NewInt(curveB)}
)

func limbsToBig(n []uint64) *big.Int {
	v := new(big.Int)
	for i := len(n) - 1; i >= 0; i-- {
		v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(n[i]))
	}

	return v
}

func bigToLimbs(v *big.Int) (n [8]uint64) {
	t := new(big.Int).Set(v)
	mask := new(big.Int).SetUint64(^uint64(0))
	for i := range n {
		n[i] = new(big.Int).And(t, mask).Uint64()
		t.Rsh(t, 64)
	}

	return n
}

// fieldCases returns raw 512-bit values that stress the weak reduction: the
// values around p and 2^512, sparse and dense limb patterns, and random
// values.
func fieldCases(rng *rand.Rand, random int) []FieldVal {
	max := new(big.Int).Lsh(big.NewInt(1), 512)
	raw := []*big.Int{
		big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(fieldC),
		new(big.Int).Sub(bigP, big.NewInt(1)), bigP,
		new(big.Int).Add(bigP, big.NewInt(1)),
		new(big.Int).Sub(max, big.NewInt(1)),
		new(big.Int).Sub(max, big.NewInt(2)),
		new(big.Int).Lsh(big.NewInt(1), 511),
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256),
			big.NewInt(1)),
	}
	for i := 0; i < random; i++ {
		raw = append(raw, new(big.Int).Rand(rng, max))
	}

	// Limbs that are all zeros or all ones exercise the carry chains.
	for i := 0; i < random; i++ {
		var f FieldVal
		for j := range f.n {
			if rng.Intn(2) == 0 {
				f.n[j] = ^uint64(0)
			}
		}
		raw = append(raw, limbsToBig(f.n[:]))
	}

	out := make([]FieldVal, len(raw))
	for i, v := range raw {
		out[i].n = bigToLimbs(v)
	}

	return out
}

func fieldBig(f *FieldVal) *big.Int {
	return limbsToBig(f.n[:])
}

// checkField compares a result with the expected integer modulo p, and also
// checks that Normalize produces the canonical representative.
func checkField(t *testing.T, name string, got *FieldVal, want *big.Int) {
	t.Helper()

	want = new(big.Int).Mod(want, bigP)
	if g := new(big.Int).Mod(fieldBig(got), bigP); g.Cmp(want) != 0 {
		t.Fatalf("%s: got %x, want %x", name, g, want)
	}

	norm := *got
	norm.Normalize()
	if fieldBig(&norm).Cmp(want) != 0 {
		t.Fatalf("%s: Normalize gave %x, want %x", name,
			fieldBig(&norm), want)
	}
}

func TestFieldArithmetic(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	cases := fieldCases(rng, 40)

	for i := range cases {
		a := &cases[i]
		ab := fieldBig(a)

		var r FieldVal
		checkField(t, "square", r.Square(a), new(big.Int).Mul(ab, ab))
		checkField(t, "negate", r.Negate(a), new(big.Int).Neg(ab))
		checkField(t, "double", r.Double(a), new(big.Int).Lsh(ab, 1))
		for _, k := range []uint64{0, 1, 3, 8, 1<<35 - 1, maxMulInt} {
			checkField(t, "mulint", r.MulInt(a, k), new(big.Int).Mul(
				ab, new(big.Int).SetUint64(k),
			))
		}

		wantInv := new(big.Int).ModInverse(ab, bigP)
		if wantInv == nil {
			wantInv = big.NewInt(0)
		}
		checkField(t, "inverse", r.Inverse(a), wantInv)

		bytes := a.Bytes()
		wantBytes := new(big.Int).Mod(ab, bigP).FillBytes(make([]byte, 64))
		if string(bytes[:]) != string(wantBytes) {
			t.Fatalf("bytes: got %x, want %x", bytes, wantBytes)
		}

		for j := range cases {
			b := &cases[j]
			bb := fieldBig(b)

			checkField(t, "mul", r.Mul(a, b), new(big.Int).Mul(ab, bb))
			checkField(t, "add", r.Add(a, b), new(big.Int).Add(ab, bb))
			checkField(t, "sub", r.Sub(a, b), new(big.Int).Sub(ab, bb))

			wantEq := new(big.Int).Mod(ab, bigP).Cmp(
				new(big.Int).Mod(bb, bigP)) == 0
			if a.Equal(b) != wantEq {
				t.Fatalf("equal(%x, %x) != %v", ab, bb, wantEq)
			}

			// Results must not depend on the output aliasing an input.
			x := *a
			checkField(t, "mul alias", x.Mul(&x, b),
				new(big.Int).Mul(ab, bb))
			x = *a
			checkField(t, "sub alias", x.Sub(b, &x),
				new(big.Int).Sub(bb, ab))
		}
	}
}

func TestFieldSqrt(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	squares := 0
	for _, a := range fieldCases(rng, 60) {
		ab := new(big.Int).Mod(fieldBig(&a), bigP)
		want := new(big.Int).ModSqrt(ab, bigP)

		var r FieldVal
		_, ok := r.Sqrt(&a)
		if ok != (want != nil) {
			t.Fatalf("sqrt(%x): ok = %v", ab, ok)
		}
		if ok {
			squares++
			checkField(t, "sqrt^2", r.Square(&r), ab)
		}
	}
	if squares < 20 {
		t.Fatalf("only %d squares tested", squares)
	}
}

func scalarCases(rng *rand.Rand, random int) []Scalar {
	raw := []*big.Int{
		big.NewInt(0), big.NewInt(1), big.NewInt(2),
		new(big.Int).Sub(bigN, big.NewInt(1)),
		new(big.Int).Sub(bigN, big.NewInt(2)),
		new(big.Int).Rsh(bigN, 1),
		new(big.Int).Add(new(big.Int).Rsh(bigN, 1), big.NewInt(1)),
		new(big.Int).Lsh(big.NewInt(1), 511),
		new(big.Int).Lsh(big.NewInt(1), 256),
		limbsToBig(endoLambda.n[:]),
	}
	for i := 0; i < random; i++ {
		raw = append(raw, new(big.Int).Rand(rng, bigN))
	}

	out := make([]Scalar, len(raw))
	for i, v := range raw {
		out[i].n = bigToLimbs(v)
	}

	return out
}

func scalarBig(s *Scalar) *big.Int {
	return limbsToBig(s.n[:])
}

func checkScalar(t *testing.T, name string, got *Scalar, want *big.Int) {
	t.Helper()

	want = new(big.Int).Mod(want, bigN)
	if scalarBig(got).Cmp(want) != 0 {
		t.Fatalf("%s: got %x, want %x", name, scalarBig(got), want)
	}
}

func TestScalarArithmetic(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	cases := scalarCases(rng, 40)

	for i := range cases {
		a := &cases[i]
		ab := scalarBig(a)

		var r Scalar
		checkScalar(t, "square", r.Square(a), new(big.Int).Mul(ab, ab))
		checkScalar(t, "negate", r.Negate(a), new(big.Int).Neg(ab))

		wantInv := new(big.Int).ModInverse(ab, bigN)
		if wantInv == nil {
			wantInv = big.NewInt(0)
		}
		checkScalar(t, "inverse", r.Inverse(a), wantInv)

		half := new(big.Int).Rsh(bigN, 1)
		if a.IsHigh() != (ab.Cmp(half) > 0) {
			t.Fatalf("IsHigh(%x) is wrong", ab)
		}

		for j := range cases {
			b := &cases[j]
			bb := scalarBig(b)

			checkScalar(t, "mul", r.Mul(a, b), new(big.Int).Mul(ab, bb))
			checkScalar(t, "add", r.Add(a, b), new(big.Int).Add(ab, bb))
			checkScalar(t, "sub", r.Sub(a, b), new(big.Int).Sub(ab, bb))
		}
	}
}

// TestScalarReduceWide feeds the reduction 1024-bit inputs that a product of
// two reduced scalars cannot reach, including the all-ones value.
func TestScalarReduceWide(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for i := 0; i < 2000; i++ {
		var w [16]uint64
		for j := range w {
			switch rng.Intn(4) {
			case 0:
				w[j] = ^uint64(0)
			case 1:
			default:
				w[j] = rng.Uint64()
			}
		}
		if i == 0 {
			for j := range w {
				w[j] = ^uint64(0)
			}
		}

		var s Scalar
		s.reduceWide(&w)
		checkScalar(t, "reduceWide", &s, limbsToBig(w[:]))
	}

	// Every pattern of all-zero and all-one limbs, which covers the
	// largest carries each folding round can see.
	for pattern := 0; pattern < 1<<16; pattern++ {
		var w [16]uint64
		for j := range w {
			if pattern>>uint(j)&1 == 1 {
				w[j] = ^uint64(0)
			}
		}

		var s Scalar
		s.reduceWide(&w)
		checkScalar(t, "reduceWide pattern", &s, limbsToBig(w[:]))
	}
}

func TestSetBytes(t *testing.T) {
	for _, v := range []*big.Int{
		big.NewInt(0), new(big.Int).Sub(bigN, big.NewInt(1)), bigN,
		new(big.Int).Sub(bigP, big.NewInt(1)), bigP,
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 512),
			big.NewInt(1)),
	} {
		var b [64]byte
		v.FillBytes(b[:])

		var s Scalar
		_, ok := s.SetBytes(&b)
		checkScalar(t, "scalar SetBytes", &s, v)
		if ok != (v.Cmp(bigN) < 0) {
			t.Fatalf("scalar SetBytes(%x): ok = %v", v, ok)
		}
		if out := s.Bytes(); ok && out != b {
			t.Fatalf("scalar round trip of %x failed", v)
		}

		var f FieldVal
		_, ok = f.SetBytes(&b)
		checkField(t, "field SetBytes", &f, v)
		if ok != (v.Cmp(bigP) < 0) {
			t.Fatalf("field SetBytes(%x): ok = %v", v, ok)
		}
	}
}

func oraclePoint(p *AffinePoint) curvesearch.Point {
	if p.Infinity {
		return curvesearch.Infinity()
	}
	x, y := p.X, p.Y
	x.Normalize()
	y.Normalize()

	return curvesearch.Point{
		X: fieldBig(&x), Y: fieldBig(&y), Z: big.NewInt(1),
	}
}

func checkPoint(t *testing.T, name string, got *JacobianPoint,
	want curvesearch.Point) {

	t.Helper()

	aff := got.Affine()
	if aff.Infinity != want.IsInfinity() {
		t.Fatalf("%s: infinity = %v", name, aff.Infinity)
	}
	if aff.Infinity {
		return
	}
	if !aff.IsOnCurve() {
		t.Fatalf("%s: result is off the curve", name)
	}

	wx, wy := oracle.Affine(want)
	if fieldBig(&aff.X).Cmp(wx) != 0 || fieldBig(&aff.Y).Cmp(wy) != 0 {
		t.Fatalf("%s: got (%x, %x), want (%x, %x)", name,
			fieldBig(&aff.X), fieldBig(&aff.Y), wx, wy)
	}
}

func TestConstants(t *testing.T) {
	g := Generator()
	if !g.IsOnCurve() {
		t.Fatal("G is off the curve")
	}

	// The package constants must match an independent derivation.
	og := oracle.Generator()
	ox, oy := oracle.Affine(og)
	if fieldBig(&g.X).Cmp(ox) != 0 || fieldBig(&g.Y).Cmp(oy) != 0 {
		t.Fatal("G differs from the derived generator")
	}
	if ox.Cmp(big.NewInt(2)) != 0 {
		t.Fatal("the derived generator does not have x = 2")
	}
	if limbsToBig(scalarN[:]).Cmp(bigN) != 0 {
		t.Fatal("scalarN is wrong")
	}
	d := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 512), bigN)
	if limbsToBig(scalarD[:]).Cmp(d) != 0 {
		t.Fatal("scalarD is wrong")
	}
	if limbsToBig(scalarHalfN[:]).Cmp(new(big.Int).Rsh(bigN, 1)) != 0 {
		t.Fatal("scalarHalfN is wrong")
	}

	glv, err := oracle.DeriveGLV(bigN, og)
	if err != nil {
		t.Fatal(err)
	}
	if fieldBig(&endoBeta).Cmp(glv.Beta) != 0 ||
		scalarBig(&endoLambda).Cmp(glv.Lambda) != 0 {

		t.Fatal("beta or lambda differs from the derived value")
	}
	negAy := new(big.Int).Neg(glv.A[1])
	if scalarBig(&endoNegAy).Cmp(negAy) != 0 ||
		scalarBig(&endoBy).Cmp(glv.B[1]) != 0 {

		t.Fatal("lattice basis differs from the derived value")
	}

	round := func(num *big.Int) *big.Int {
		num = new(big.Int).Lsh(num, 769)
		num.Add(num, bigN)
		return num.Quo(num, new(big.Int).Lsh(bigN, 1))
	}
	if limbsToBig(endoG1[:]).Cmp(round(glv.B[1])) != 0 ||
		limbsToBig(endoG2[:]).Cmp(round(negAy)) != 0 {

		t.Fatal("g1 or g2 differs from the derived value")
	}
}

func TestGroupLaw(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	g := Generator()
	og := oraclePoint(&g)

	inf := JacobianPoint{Infinity: true}

	for i := 0; i < 30; i++ {
		k1 := new(big.Int).Rand(rng, bigN)
		k2 := new(big.Int).Rand(rng, bigN)
		o1, o2 := oracle.Mul(k1, og), oracle.Mul(k2, og)

		s1, s2 := Scalar{bigToLimbs(k1)}, Scalar{bigToLimbs(k2)}
		p1, p2 := ScalarBaseMult(&s1), ScalarBaseMult(&s2)
		a1, a2 := p1.Affine(), p2.Affine()
		checkPoint(t, "base mult", &p1, o1)

		var r JacobianPoint
		checkPoint(t, "add", r.Add(&p1, &p2), oracle.Add(o1, o2))
		checkPoint(t, "add affine", r.AddAffine(&p1, &a2),
			oracle.Add(o1, o2))
		checkPoint(t, "double", r.Double(&p1), oracle.Double(o1))
		checkPoint(t, "add self", r.Add(&p1, &p1), oracle.Double(o1))
		checkPoint(t, "add affine self", r.AddAffine(&p1, &a1),
			oracle.Double(o1))

		var neg AffinePoint
		neg.Negate(&a1)
		checkPoint(t, "add negation", r.AddAffine(&p1, &neg),
			curvesearch.Infinity())
		checkPoint(t, "add infinity", r.Add(&p1, &inf), o1)
		checkPoint(t, "infinity add", r.AddAffine(&inf, &a1), o1)

		// Aliased outputs.
		r = p1
		checkPoint(t, "double alias", r.Double(&r), oracle.Double(o1))
		r = p1
		checkPoint(t, "add alias", r.Add(&r, &p2), oracle.Add(o1, o2))
	}
}

// splitCheck verifies one decomposition and returns the larger bit length.
func splitCheck(t *testing.T, k *Scalar) int {
	t.Helper()

	k1, k2, neg1, neg2 := splitLambda(k)
	b1, b2 := scalarBig(&k1), scalarBig(&k2)
	if neg1 {
		b1.Neg(b1)
	}
	if neg2 {
		b2.Neg(b2)
	}

	sum := new(big.Int).Mul(b2, scalarBig(&endoLambda))
	sum.Add(sum, b1).Mod(sum, bigN)
	if sum.Cmp(scalarBig(k)) != 0 {
		t.Fatalf("split of %x does not recombine", scalarBig(k))
	}

	return max(k1.bitLen(), k2.bitLen())
}

func TestSplitLambda(t *testing.T) {
	rng := rand.New(rand.NewSource(6))
	worst := 0
	for _, k := range scalarCases(rng, 20000) {
		worst = max(worst, splitCheck(t, &k))
	}

	// The bound proven in the comment on splitLambda.
	if worst > 256 {
		t.Fatalf("split halves reach %d bits", worst)
	}
	t.Logf("largest split half: %d bits", worst)
}

func TestScalarMult(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	g := Generator()
	og := oraclePoint(&g)

	scalars := scalarCases(rng, 25)
	for i := range scalars {
		a := &scalars[i]
		b := &scalars[(i*7+3)%len(scalars)]
		ab, bb := scalarBig(a), scalarBig(b)

		// Use a varying point, including G itself.
		pk := new(big.Int).Rand(rng, bigN)
		if i%5 == 0 {
			pk.SetInt64(1)
		}
		op := oracle.Mul(pk, og)
		ps := Scalar{bigToLimbs(pk)}
		pj := ScalarBaseMult(&ps)
		p := pj.Affine()

		want := oracle.Mul(ab, op)
		r := ScalarMult(a, &p)
		checkPoint(t, "ScalarMult", &r, want)
		r = scalarMultPlain(a, &p)
		checkPoint(t, "scalarMultPlain", &r, want)

		r = ScalarBaseMult(a)
		checkPoint(t, "ScalarBaseMult", &r, oracle.Mul(ab, og))

		r = DoubleScalarMult(a, &p, b)
		checkPoint(t, "DoubleScalarMult", &r,
			oracle.Add(want, oracle.Mul(bb, og)))
		r = DoubleScalarMult(nil, &p, b)
		checkPoint(t, "DoubleScalarMult nil a", &r, oracle.Mul(bb, og))
	}
}

// TestEndomorphism checks that scaling x by beta multiplies by lambda.
func TestEndomorphism(t *testing.T) {
	g := Generator()
	lg := ScalarMult(&endoLambda, &g)
	got := lg.Affine()

	var want AffinePoint
	want.X.Mul(&g.X, &endoBeta).Normalize()
	want.Y = g.Y
	if !got.Equal(&want) {
		t.Fatal("lambda*G != (beta*Gx, Gy)")
	}
}

// TestWideProducts checks the unreduced products and the field reduction
// against math/big, without going through the Mul and Square wrappers.
func TestWideProducts(t *testing.T) {
	rng := rand.New(rand.NewSource(8))
	cases := fieldCases(rng, 40)

	for i := range cases {
		a := &cases[i]
		ab := fieldBig(a)

		var w [16]uint64
		sqr8(&w, &a.n)
		if limbsToBig(w[:]).Cmp(new(big.Int).Mul(ab, ab)) != 0 {
			t.Fatalf("sqr8(%x) is wrong", ab)
		}

		for j := range cases {
			b := &cases[j]
			bb := fieldBig(b)
			want := new(big.Int).Mul(ab, bb)

			mul8(&w, &a.n, &b.n)
			if limbsToBig(w[:]).Cmp(want) != 0 {
				t.Fatalf("mul8(%x, %x) is wrong", ab, bb)
			}

			var r FieldVal
			reduce(&r.n, &w)
			checkField(t, "reduce", &r, want)
		}
	}

	// The reduction must also take inputs no product reaches, up to the
	// all-ones value, which gives the largest first-fold carry.
	for pattern := 0; pattern < 1<<16; pattern++ {
		var w [16]uint64
		for j := range w {
			if pattern>>uint(j)&1 == 1 {
				w[j] = ^uint64(0)
			}
		}

		var r FieldVal
		reduce(&r.n, &w)
		checkField(t, "reduce pattern", &r, limbsToBig(w[:]))
	}
}

// TestFieldExponents re-derives the exponent decompositions that the Fermat
// inverse and the square root are built on.
func TestFieldExponents(t *testing.T) {
	run := new(big.Int).Lsh(big.NewInt(1), 483)
	run.Sub(run, big.NewInt(1))

	inv := new(big.Int).Lsh(run, 29)
	inv.Add(inv, big.NewInt(invTail))
	if inv.Cmp(new(big.Int).Sub(bigP, big.NewInt(2))) != 0 {
		t.Fatal("the inversion exponent is not p - 2")
	}

	sqrt := new(big.Int).Lsh(run, 27)
	sqrt.Add(sqrt, big.NewInt(sqrtTail))
	want := new(big.Int).Add(bigP, big.NewInt(1))
	if new(big.Int).Lsh(sqrt, 2).Cmp(want) != 0 {
		t.Fatal("the square root exponent is not (p + 1)/4")
	}

	// The run of ones itself, against a plain modular exponentiation.
	rng := rand.New(rand.NewSource(9))
	for _, a := range fieldCases(rng, 20) {
		var r FieldVal
		r.pow2_483m1(&a)
		checkField(t, "pow2_483m1", &r,
			new(big.Int).Exp(fieldBig(&a), run, bigP))
	}

	// MulInt's limit is the largest k with k*fieldC at most 2^64.
	two64 := new(big.Int).Lsh(big.NewInt(1), 64)
	k := new(big.Int).SetUint64(maxMulInt)
	c := big.NewInt(fieldC)
	if new(big.Int).Mul(k, c).Cmp(two64) > 0 ||
		new(big.Int).Mul(k.Add(k, big.NewInt(1)), c).Cmp(two64) <= 0 {

		t.Fatal("maxMulInt is not floor(2^64 / fieldC)")
	}
}

// TestScalarReduceWideExtremes feeds the reduction the values at the edges
// of each folding round: the largest input, the largest product of two
// scalars, and the neighbours of multiples of n and of 2^512.
func TestScalarReduceWideExtremes(t *testing.T) {
	one := big.NewInt(1)
	two512 := new(big.Int).Lsh(one, 512)
	max := new(big.Int).Lsh(one, 1024)
	max.Sub(max, one)
	nm1 := new(big.Int).Sub(bigN, one)
	d := new(big.Int).Sub(two512, bigN)

	check := func(v *big.Int) {
		t.Helper()
		if v.Sign() < 0 || v.Cmp(max) > 0 {
			return
		}

		var w [16]uint64
		t16 := new(big.Int).Set(v)
		mask := new(big.Int).SetUint64(^uint64(0))
		for i := range w {
			w[i] = new(big.Int).And(t16, mask).Uint64()
			t16.Rsh(t16, 64)
		}

		var s Scalar
		s.reduceWide(&w)
		checkScalar(t, "reduceWide extreme", &s, v)
	}
	around := func(v *big.Int) {
		t.Helper()
		for delta := int64(-3); delta <= 3; delta++ {
			check(new(big.Int).Add(v, big.NewInt(delta)))
		}
	}

	around(max)
	around(new(big.Int).Mul(nm1, nm1))
	around(new(big.Int).Mul(bigN, bigN))
	around(new(big.Int).Mul(two512, two512))

	// Multipliers that are small, that sit at each limb boundary, and
	// that are as large as the input width allows.
	mults := []*big.Int{
		big.NewInt(0), one, big.NewInt(2), big.NewInt(3), big.NewInt(4),
		big.NewInt(5), big.NewInt(9), d, nm1, bigN,
		new(big.Int).Sub(two512, one),
		new(big.Int).Rsh(max, 512),
		new(big.Int).Quo(max, bigN),
	}
	for i := uint(1); i < 512; i++ {
		if i%64 <= 1 || i%64 == 63 || i == 257 || i == 258 {
			mults = append(mults, new(big.Int).Lsh(one, i))
			mults = append(mults, new(big.Int).Sub(
				new(big.Int).Lsh(one, i), one,
			))
		}
	}
	for _, m := range mults {
		around(new(big.Int).Mul(m, bigN))
		around(new(big.Int).Mul(m, two512))

		// Values whose low half is just below 2^512, so that every
		// later round starts from the largest low part.
		v := new(big.Int).Mul(m, two512)
		around(v.Add(v, new(big.Int).Sub(two512, one)))
		v = new(big.Int).Mul(m, two512)
		around(v.Add(v, nm1))
	}

	// Inputs that leave the last rounds on their boundaries: a low half
	// within a few multiples of D below 2^512, under a small high half.
	for hi := int64(0); hi <= 5; hi++ {
		for k := int64(0); k <= 6; k++ {
			v := new(big.Int).Mul(big.NewInt(hi), two512)
			v.Add(v, two512)
			v.Sub(v, new(big.Int).Mul(big.NewInt(k), d))
			around(v)
		}
	}
}

// TestMulShift checks the rounded multiply-and-shift of the split against
// exact integer arithmetic.
func TestMulShift(t *testing.T) {
	rng := rand.New(rand.NewSource(10))
	half := new(big.Int).Lsh(big.NewInt(1), 767)
	for _, k := range scalarCases(rng, 5000) {
		for _, g := range []*[8]uint64{&endoG1, &endoG2} {
			got := mulShift768(&k, g)

			want := new(big.Int).Mul(scalarBig(&k), limbsToBig(g[:]))
			want.Add(want, half).Rsh(want, 768)
			if scalarBig(&got).Cmp(want) != 0 {
				t.Fatalf("mulShift768(%x) is wrong", scalarBig(&k))
			}
		}
	}
}

// TestFoldWrap drives the last step of the reduction, where the second fold
// itself wraps past 2^512. That happens when the first fold lands within
// carry*fieldC of 2^512 after carrying, which no random input does. A product
// that is congruent to a value s in [fieldC, 2*fieldC) gets there: the folded
// sum is then s + p, apart from the rare case of a first-fold carry below two.
func TestFoldWrap(t *testing.T) {
	rng := rand.New(rand.NewSource(12))
	roots := 0
	for j := int64(0); j < 200; j++ {
		s := big.NewInt(fieldC + j)

		// A square root of s squares to it.
		if rt := new(big.Int).ModSqrt(s, bigP); rt != nil {
			roots++
			for _, v := range []*big.Int{rt, new(big.Int).Sub(bigP, rt)} {
				a := FieldVal{bigToLimbs(v)}

				var r FieldVal
				checkField(t, "square wrap", r.Square(&a), s)
				if fieldBig(&r).Cmp(s) != 0 {
					t.Fatalf("square of a root of %d is not reduced", s)
				}
				checkField(t, "mul wrap", r.Mul(&a, &a), s)

				var wide [16]uint64
				sqr8(&wide, &a.n)
				reduce(&r.n, &wide)
				checkField(t, "reduce wrap", &r, s)
			}
		}

		// So does any pair of factors a and s/a.
		ab := new(big.Int).Rand(rng, bigP)
		bb := new(big.Int).ModInverse(ab, bigP)
		bb.Mul(bb, s).Mod(bb, bigP)
		a, b := FieldVal{bigToLimbs(ab)}, FieldVal{bigToLimbs(bb)}

		var r FieldVal
		checkField(t, "mul wrap", r.Mul(&a, &b), s)
		if fieldBig(&r).Cmp(s) != 0 {
			t.Fatalf("product congruent to %d is not reduced", s)
		}
	}
	if roots < 50 {
		t.Fatalf("only %d square roots tested", roots)
	}
}

// TestOffCurvePoints checks that zero-value points and small-order points on
// the twists of y^2 = x^3 + 7 are rejected cleanly instead of corrupting the
// shared-z multiplication table.
func TestOffCurvePoints(t *testing.T) {
	var zeroJac JacobianPoint
	if aff := zeroJac.Affine(); !aff.Infinity {
		t.Fatal("zero-value JacobianPoint did not convert to infinity")
	}

	var tbl [tableSizeP]AffinePoint
	inf := AffinePoint{Infinity: true}
	if _, ok := oddMultiplesGlobalZ(&inf, &tbl); ok {
		t.Fatal("oddMultiplesGlobalZ accepted infinity")
	}

	// Order-3 inflection point (0, sqrt(-7)) on the quadratic twist
	// y^2 = x^3 - 7.
	var negB, y3 FieldVal
	negB.SetInt(curveB)
	negB.Negate(&negB)
	if _, ok := y3.Sqrt(&negB); !ok {
		t.Fatal("-curveB is not a square modulo p")
	}
	t3 := AffinePoint{Y: y3}

	var oneField FieldVal
	oneField.SetInt(1)
	badPoints := []AffinePoint{
		{},
		{X: generatorX},
		{Y: oneField},
		t3,
	}

	orders, err := curvesearch.SixOrders(bigP)
	if err != nil {
		t.Fatal(err)
	}
	for _, ord := range orders {
		if ord.Cmp(bigN) == 0 {
			continue
		}
		for _, q := range []int64{3, 5, 7, 11, 13} {
			qb := big.NewInt(q)
			if new(big.Int).Mod(ord, qb).Sign() != 0 {
				continue
			}
			cof := new(big.Int).Quo(ord, qb)
			for b := int64(1); b < 50; b++ {
				if b == curveB {
					continue
				}
				tw := &curvesearch.Curve{P: bigP, B: big.NewInt(b)}
				pt, ok := tw.Lift(big.NewInt(1))
				if !ok {
					pt, ok = tw.Lift(big.NewInt(2))
				}
				if !ok || !tw.Mul(ord, pt).IsInfinity() {
					continue
				}
				tq := tw.Mul(cof, pt)
				if tq.IsInfinity() || !tw.Mul(qb, tq).IsInfinity() {
					continue
				}
				tx, ty := tw.Affine(tq)
				badPoints = append(badPoints, AffinePoint{
					X: FieldVal{bigToLimbs(tx)},
					Y: FieldVal{bigToLimbs(ty)},
				})
				break
			}
		}
	}

	var bOne Scalar
	bOne.SetInt(1)
	for _, kv := range []uint64{0, 1, 3, 7, 11, 15} {
		var k Scalar
		k.SetInt(kv)

		if r := ScalarMult(&k, nil); !r.Infinity {
			t.Fatalf("ScalarMult(%d, nil) was not infinity", kv)
		}
		if r := scalarMultPlain(&k, nil); !r.Infinity {
			t.Fatalf("scalarMultPlain(%d, nil) was not infinity", kv)
		}
		if r := DoubleScalarMult(&k, nil, &bOne); !r.Infinity {
			t.Fatalf("DoubleScalarMult(%d, nil, 1) was not infinity", kv)
		}

		for i := range badPoints {
			p := &badPoints[i]
			if p.IsOnCurve() {
				t.Fatalf("off-curve test point %d passed IsOnCurve", i)
			}
			if _, ok := oddMultiplesGlobalZ(p, &tbl); ok {
				t.Fatalf("oddMultiplesGlobalZ accepted point %d", i)
			}
			if r := ScalarMult(&k, p); !r.Infinity || !r.Affine().Infinity {
				t.Fatalf("ScalarMult(%d, bad[%d]) did not return infinity", kv, i)
			}
			if r := scalarMultPlain(&k, p); !r.Infinity || !r.Affine().Infinity {
				t.Fatalf("scalarMultPlain(%d, bad[%d]) did not return infinity", kv, i)
			}
			if r := DoubleScalarMult(&k, p, &bOne); !r.Infinity || !r.Affine().Infinity {
				t.Fatalf("DoubleScalarMult(%d, bad[%d], 1) did not return infinity", kv, i)
			}
		}
	}

	g := Generator()
	r := DoubleScalarMult(&bOne, &inf, &bOne)
	if aff := r.Affine(); !aff.Equal(&g) {
		t.Fatal("1*O + 1*G != G")
	}
	r = DoubleScalarMult(nil, nil, &bOne)
	if aff := r.Affine(); !aff.Equal(&g) {
		t.Fatal("DoubleScalarMult(nil, nil, 1) != G")
	}
	r = DoubleScalarMult(nil, &AffinePoint{}, &bOne)
	if aff := r.Affine(); !aff.Equal(&g) {
		t.Fatal("DoubleScalarMult(nil, zero, 1) != G")
	}
}
