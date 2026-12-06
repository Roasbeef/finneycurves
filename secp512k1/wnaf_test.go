package secp512k1

import (
	"math/big"
	"math/rand"
	"testing"
)

// TestWnaf checks the recoding on its own: the digits sum back to the scalar,
// each nonzero digit is odd and in range, nonzero digits are at least w
// positions apart, and the length fits the buffer.
func TestWnaf(t *testing.T) {
	rng := rand.New(rand.NewSource(41))

	var cases []Scalar
	for i := 0; i < 2000; i++ {
		var s Scalar
		for j := range s.n {
			s.n[j] = rng.Uint64()
		}
		s.reduceOnce(0)
		cases = append(cases, s)
	}

	// Half-width scalars, as the GLV split produces, with every low limb
	// pattern of zeros and ones, and the largest scalar.
	for m := 0; m < 16; m++ {
		var s Scalar
		for j := 0; j < 4; j++ {
			if m>>uint(j)&1 == 1 {
				s.n[j] = ^uint64(0)
			}
		}
		cases = append(cases, s)
	}
	var top Scalar
	top.n = scalarN
	top.n[0]--
	cases = append(cases, top)

	for _, w := range []uint{windowP, windowG} {
		for _, k := range cases {
			var out [wnafLen]int16
			n := wnaf(&out, &k, w)

			sum := new(big.Int)
			last := -int(w)
			for i := n - 1; i >= 0; i-- {
				sum.Lsh(sum, 1)
				sum.Add(sum, big.NewInt(int64(out[i])))
			}
			for i := 0; i < wnafLen; i++ {
				d := int(out[i])
				if d == 0 {
					continue
				}
				if i >= n {
					t.Fatalf("w=%d: digit past length", w)
				}
				if d&1 == 0 || d <= -(1<<(w-1)) ||
					d >= 1<<(w-1) {

					t.Fatalf("w=%d: bad digit %d", w, d)
				}
				if i-last < int(w) {
					t.Fatalf("w=%d: digits too close", w)
				}
				last = i
			}
			if sum.Cmp(scalarBig(&k)) != 0 {
				t.Fatalf("w=%d: digits do not sum to k", w)
			}
		}
	}
}
