package secp384k1

import (
	"math/big"
	"math/rand"
	"testing"
)

// TestInverseVar checks the safegcd inverses against math/big and against
// the Fermat inverses, over the edge cases and random values.
func TestInverseVar(t *testing.T) {
	rng := rand.New(rand.NewSource(11))

	for _, a := range fieldCases(rng, 2000) {
		var got, fermat FieldVal
		got.InverseVar(&a)
		fermat.Inverse(&a)

		v := new(big.Int).Mod(fieldBig(&a), bigP)
		want := new(big.Int)
		if v.Sign() != 0 {
			want.ModInverse(v, bigP)
		}
		checkField(t, "InverseVar", &got, want)
		if !got.Equal(&fermat) {
			t.Fatalf("InverseVar and Inverse disagree for %x", v)
		}
	}

	// Small values and their negations make the divstep batches end
	// early or run long.
	for i := uint64(0); i < 2000; i++ {
		var a, got FieldVal
		a.SetInt(i)
		if i%2 == 1 {
			a.Negate(&a)
		}
		got.InverseVar(&a)

		v := new(big.Int).Mod(fieldBig(&a), bigP)
		want := new(big.Int)
		if v.Sign() != 0 {
			want.ModInverse(v, bigP)
		}
		checkField(t, "InverseVar small", &got, want)
	}

	for _, a := range scalarCases(rng, 2000) {
		var got, fermat Scalar
		got.InverseVar(&a)
		fermat.Inverse(&a)

		want := new(big.Int)
		if v := scalarBig(&a); v.Sign() != 0 {
			want.ModInverse(v, bigN)
		}
		checkScalar(t, "InverseVar", &got, want)
		if !got.Equal(&fermat) {
			t.Fatalf("scalar InverseVar and Inverse disagree")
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
