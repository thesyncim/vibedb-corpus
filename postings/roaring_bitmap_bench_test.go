package postings

import (
	"math/rand/v2"
	"testing"
)

func BenchmarkLane31EBitmapKernels(b *testing.B) {
	rng := rand.New(rand.NewPCG(0x31E0001, 0x31E0002))
	bmA := make([]byte, vrpBmpBytes)
	bmB := make([]byte, vrpBmpBytes)
	dst := make([]byte, vrpBmpBytes)
	for i := range vrpBmpBytes {
		bmA[i] = byte(rng.Uint32())
		bmB[i] = byte(rng.Uint32())
	}
	b.Run("PopCount", func(b *testing.B) {
		b.SetBytes(vrpBmpBytes)
		b.ReportAllocs()
		var s int
		for b.Loop() {
			s += rpBitmapPopCount(bmA)
		}
		_ = s
	})
	b.Run("AndCount", func(b *testing.B) {
		b.SetBytes(vrpBmpBytes * 2)
		b.ReportAllocs()
		var s int
		for b.Loop() {
			s += rpBitmapAndCount(bmA, bmB)
		}
		_ = s
	})
	b.Run("AndInto", func(b *testing.B) {
		b.SetBytes(vrpBmpBytes * 3)
		b.ReportAllocs()
		var s int
		for b.Loop() {
			s += rpBitmapAndInto(dst, bmA, bmB)
		}
		_ = s
	})
	b.Run("OrInto", func(b *testing.B) {
		b.SetBytes(vrpBmpBytes * 3)
		b.ReportAllocs()
		var s int
		for b.Loop() {
			s += rpBitmapOrInto(dst, bmA, bmB)
		}
		_ = s
	})
	b.Run("AndNotInto", func(b *testing.B) {
		b.SetBytes(vrpBmpBytes * 3)
		b.ReportAllocs()
		var s int
		for b.Loop() {
			s += rpBitmapAndNotInto(dst, bmA, bmB)
		}
		_ = s
	})
}
