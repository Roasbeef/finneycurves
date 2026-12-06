package secp512k1

import (
	"math/big"
	"math/rand"
	"testing"
)

// TestInverse checks both safegcd inverses against math/big and against
// the Fermat inverses, over the edge cases and random values.
func TestInverse(t *testing.T) {
	rng := rand.New(rand.NewSource(11))

	for _, a := range fieldCases(rng, 2000) {
		var got, fermat, ct FieldVal
		got.InverseVar(&a)
		fermat.inverseFermat(&a)
		ct.Inverse(&a)

		v := new(big.Int).Mod(fieldBig(&a), bigP)
		want := new(big.Int)
		if v.Sign() != 0 {
			want.ModInverse(v, bigP)
		}
		checkField(t, "InverseVar", &got, want)
		checkField(t, "Inverse", &ct, want)
		if !got.Equal(&fermat) {
			t.Fatalf("safegcd and Fermat disagree for %x", v)
		}
	}

	// Small values and their negations make the divstep batches end
	// early or run long.
	for i := uint64(0); i < 2000; i++ {
		var a, got, ct FieldVal
		a.SetInt(i)
		if i%2 == 1 {
			a.Negate(&a)
		}
		got.InverseVar(&a)
		ct.Inverse(&a)

		v := new(big.Int).Mod(fieldBig(&a), bigP)
		want := new(big.Int)
		if v.Sign() != 0 {
			want.ModInverse(v, bigP)
		}
		checkField(t, "InverseVar small", &got, want)
		checkField(t, "Inverse small", &ct, want)
	}

	for _, a := range scalarCases(rng, 2000) {
		var got, fermat, ct Scalar
		got.InverseVar(&a)
		fermat.inverseFermat(&a)
		ct.Inverse(&a)

		want := new(big.Int)
		if v := scalarBig(&a); v.Sign() != 0 {
			want.ModInverse(v, bigN)
		}
		checkScalar(t, "InverseVar", &got, want)
		checkScalar(t, "Inverse", &ct, want)
		if !got.Equal(&fermat) {
			t.Fatalf("scalar safegcd and Fermat disagree")
		}
	}
}

// TestModInfo checks the modulus-dependent safegcd constants against
// math/big: the signed62 form of each modulus, its inverse modulo 2^62, and
// the round trip between the two limb layouts.
func TestModInfo(t *testing.T) {
	two62 := new(big.Int).Lsh(big.NewInt(1), 62)
	signedBig := func(v *signed62) *big.Int {
		r := new(big.Int)
		for i := len(v) - 1; i >= 0; i-- {
			r.Lsh(r, 62).Add(r, big.NewInt(v[i]))
		}

		return r
	}

	for _, c := range []struct {
		name string
		info *modInfo
		mod  *big.Int
	}{
		{"field", &fieldModInfo, bigP},
		{"scalar", &scalarModInfo, bigN},
	} {
		if signedBig(&c.info.modulus).Cmp(c.mod) != 0 {
			t.Fatalf("%s: signed62 modulus is wrong", c.name)
		}
		for i, limb := range c.info.modulus {
			if limb < 0 || limb > m62 {
				t.Fatalf("%s: modulus limb %d is not normalized",
					c.name, i)
			}
		}
		if c.info.modulus[8]>>16 != 0 {
			t.Fatalf("%s: top limb holds more than 16 bits", c.name)
		}

		want := new(big.Int).ModInverse(c.mod, two62)
		if new(big.Int).SetUint64(c.info.inv62).Cmp(want) != 0 {
			t.Fatalf("%s: inv62 is wrong", c.name)
		}
	}

	rng := rand.New(rand.NewSource(72))
	for _, a := range fieldCases(rng, 200) {
		v := toSigned62(&a.n)
		if signedBig(&v).Cmp(fieldBig(&a)) != 0 {
			t.Fatalf("toSigned62(%x) is wrong", fieldBig(&a))
		}
		if fromSigned62(&v) != a.n {
			t.Fatalf("signed62 round trip of %x failed", fieldBig(&a))
		}
	}

	// The fixed batch count covers the divstep bound for 512-bit inputs.
	if bound := (49*512 + 57) / 17; ctBatches*62 < bound {
		t.Fatalf("%d batches run fewer than %d divsteps", ctBatches, bound)
	}
}

// TestFieldSqrMatchesSqr8 pins the fused squaring to the split one. fieldSqr
// repeats the body of sqr8, so nothing else keeps the two in step.
func TestFieldSqrMatchesSqr8(t *testing.T) {
	rng := rand.New(rand.NewSource(71))
	for _, a := range fieldCases(rng, 5000) {
		var fused, split [8]uint64
		var wide [16]uint64
		fieldSqr(&fused, &a.n)
		sqr8(&wide, &a.n)
		reduce(&split, &wide)
		if fused != split {
			t.Fatalf("fieldSqr and sqr8 disagree for %x", fieldBig(&a))
		}
	}
}

func BenchmarkFieldInverseVar(b *testing.B) {
	x, _, _, _, _ := benchInputs()
	for i := 0; i < b.N; i++ {
		x.InverseVar(&x)
	}
}

func BenchmarkScalarInverseVar(b *testing.B) {
	_, _, k, _, _ := benchInputs()
	for i := 0; i < b.N; i++ {
		k.InverseVar(&k)
	}
}

func BenchmarkFieldInverseFermat(b *testing.B) {
	x, _, _, _, _ := benchInputs()
	for i := 0; i < b.N; i++ {
		x.inverseFermat(&x)
	}
}

func BenchmarkScalarInverseFermat(b *testing.B) {
	_, _, k, _, _ := benchInputs()
	for i := 0; i < b.N; i++ {
		k.inverseFermat(&k)
	}
}
