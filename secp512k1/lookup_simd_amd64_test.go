//go:build goexperiment.simd && amd64

package secp512k1

import "testing"

// amd64Lookups lists the vector lookups this CPU can run.
func amd64Lookups() map[string]func(*AffinePoint,
	*[1<<baseWindow - 1]AffinePoint, uint64) {

	m := map[string]func(*AffinePoint, *[1<<baseWindow - 1]AffinePoint,
		uint64){}
	if haveAVX2 {
		m["AVX2"] = baseLookupAVX2
	}
	if haveAVX512 {
		m["AVX512"] = baseLookupAVX512
	}

	return m
}

// TestBaseLookupVectors checks each vector lookup the CPU supports against the
// portable one, for every table row and every digit.
func TestBaseLookupVectors(t *testing.T) {
	genOnce.Do(initTables)

	// A version the CPU lacks is not run at all, so the log says which
	// ones this run covered.
	t.Logf("covered: AVX2 %v, AVX-512 %v", haveAVX2, haveAVX512)

	for name, lookup := range amd64Lookups() {
		for i := range baseTable {
			for d := uint64(0); d < 1<<baseWindow; d++ {
				var got, want AffinePoint
				lookup(&got, &baseTable[i], d)
				baseLookupGeneric(&want, &baseTable[i], d)
				if got != want {
					t.Fatalf("%s row %d digit %d: lookup "+
						"differs", name, i, d)
				}
			}
		}
	}
}

func BenchmarkBaseLookupAVX2(b *testing.B) {
	if !haveAVX2 {
		b.Skip("no AVX2")
	}
	genOnce.Do(initTables)
	var e AffinePoint
	for i := 0; i < b.N; i++ {
		baseLookupAVX2(&e, &baseTable[i%128], uint64(i%16))
	}
}

func BenchmarkBaseLookupAVX512(b *testing.B) {
	if !haveAVX512 {
		b.Skip("no AVX-512")
	}
	genOnce.Do(initTables)
	var e AffinePoint
	for i := 0; i < b.N; i++ {
		baseLookupAVX512(&e, &baseTable[i%128], uint64(i%16))
	}
}
