package secp512k1

import "testing"

// TestBaseLookupMatchesGeneric checks the lookup this build selects against
// the portable one, for every table row and every digit.
func TestBaseLookupMatchesGeneric(t *testing.T) {
	genOnce.Do(initTables)

	for i := range baseTable {
		for d := uint64(0); d < 1<<baseWindow; d++ {
			var got, want AffinePoint
			baseLookup(&got, &baseTable[i], d)
			baseLookupGeneric(&want, &baseTable[i], d)
			if got != want {
				t.Fatalf("row %d digit %d: lookup differs", i, d)
			}
		}
	}
}

func BenchmarkBaseLookupGeneric(b *testing.B) {
	genOnce.Do(initTables)
	var e AffinePoint
	for i := 0; i < b.N; i++ {
		baseLookupGeneric(&e, &baseTable[i%128], uint64(i%16))
	}
}
