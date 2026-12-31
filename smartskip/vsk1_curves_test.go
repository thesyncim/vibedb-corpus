package smartskip

import (
	"math"
	"math/rand"
	"testing"
)

func TestVSK1CurveBijectionAndLocality(t *testing.T) {
	// 2D Morton & Hilbert bijection over 64x64 grid + unit-Manhattan adjacency for Hilbert.
	var prevX, prevY uint32
	for d := range uint64(64 * 64) {
		hx, hy := hilbertDecode2D(d)
		if got := hilbertEncode2D(hx, hy); got != d {
			t.Fatalf("Hilbert2D round-trip d=%d -> (%d,%d) -> %d", d, hx, hy, got)
		}
		if d > 0 {
			dist := int(math.Abs(float64(int64(hx)-int64(prevX))) + math.Abs(float64(int64(hy)-int64(prevY))))
			if dist != 1 {
				t.Fatalf("Hilbert2D step d=%d not adjacent: (%d,%d) -> (%d,%d) dist=%d", d, prevX, prevY, hx, hy, dist)
			}
		}
		prevX, prevY = hx, hy
	}
	// Full 32-bit random 2D Morton & Hilbert round-trip.
	rng := rand.New(rand.NewSource(2026))
	for _, pair := range [][2]uint32{
		{0, 0}, {math.MaxUint32, 0}, {0, math.MaxUint32}, {math.MaxUint32, math.MaxUint32},
		{1, 2}, {1<<31 - 1, 1 << 31},
	} {
		mx, my := mortonDecode2D(mortonEncode2D(pair[0], pair[1]))
		if mx != pair[0] || my != pair[1] {
			t.Fatalf("Morton2D(%v) -> (%d,%d)", pair, mx, my)
		}
		hx, hy := hilbertDecode2D(hilbertEncode2D(pair[0], pair[1]))
		if hx != pair[0] || hy != pair[1] {
			t.Fatalf("Hilbert2D(%v) -> (%d,%d)", pair, hx, hy)
		}
	}
	for range 10000 {
		x, y := rng.Uint32(), rng.Uint32()
		if mx, my := mortonDecode2D(mortonEncode2D(x, y)); mx != x || my != y {
			t.Fatalf("Morton2D random (%d,%d) -> (%d,%d)", x, y, mx, my)
		}
		if hx, hy := hilbertDecode2D(hilbertEncode2D(x, y)); hx != x || hy != y {
			t.Fatalf("Hilbert2D random (%d,%d) -> (%d,%d)", x, y, hx, hy)
		}
	}

	// 3D Morton & Hilbert bijection + unit-Manhattan adjacency over 8x8x8 cube.
	var px3, py3, pz3 uint32
	for d := range uint64(8 * 8 * 8) {
		hx, hy, hz := hilbertDecode3D(d)
		if got := hilbertEncode3D(hx, hy, hz); got != d {
			t.Fatalf("Hilbert3D round-trip d=%d -> (%d,%d,%d) -> %d", d, hx, hy, hz, got)
		}
		if d > 0 {
			dist := int(math.Abs(float64(int64(hx)-int64(px3))) +
				math.Abs(float64(int64(hy)-int64(py3))) +
				math.Abs(float64(int64(hz)-int64(pz3))))
			if dist != 1 {
				t.Fatalf("Hilbert3D step d=%d not adjacent: (%d,%d,%d)->(%d,%d,%d) dist=%d", d, px3, py3, pz3, hx, hy, hz, dist)
			}
		}
		px3, py3, pz3 = hx, hy, hz
	}
	for range 10000 {
		x, y, z := rng.Uint32()&vsk1MaxCoord3D, rng.Uint32()&vsk1MaxCoord3D, rng.Uint32()&vsk1MaxCoord3D
		if mx, my, mz := mortonDecode3D(mortonEncode3D(x, y, z)); mx != x || my != y || mz != z {
			t.Fatalf("Morton3D random (%d,%d,%d) -> (%d,%d,%d)", x, y, z, mx, my, mz)
		}
		if hx, hy, hz := hilbertDecode3D(hilbertEncode3D(x, y, z)); hx != x || hy != y || hz != z {
			t.Fatalf("Hilbert3D random (%d,%d,%d) -> (%d,%d,%d)", x, y, z, hx, hy, hz)
		}
	}

	// Morton box bounds monotonicity.
	lo, hi := mortonEncode2D(10, 20), mortonEncode2D(50, 80)
	for x := uint32(10); x <= 50; x += 5 {
		for y := uint32(20); y <= 80; y += 5 {
			c := mortonEncode2D(x, y)
			if c < lo || c > hi {
				t.Fatalf("Morton code %d out of [%d, %d]", c, lo, hi)
			}
		}
	}
}

func TestVSK1HilbertRangeExact(t *testing.T) {
	// Exhaustive 2D check over all boxes in an 8x8 grid.
	for x0 := uint32(0); x0 < 8; x0++ {
		for x1 := x0; x1 < 8; x1++ {
			for y0 := uint32(0); y0 < 8; y0++ {
				for y1 := y0; y1 < 8; y1++ {
					gotMin, gotMax := hilbertRange2D(x0, x1, y0, y1)
					wantMin, wantMax := uint64(math.MaxUint64), uint64(0)
					for x := x0; x <= x1; x++ {
						for y := y0; y <= y1; y++ {
							c := hilbertEncode2D(x, y)
							wantMin = min(wantMin, c)
							wantMax = max(wantMax, c)
						}
					}
					if gotMin != wantMin || gotMax != wantMax {
						t.Fatalf("hilbertRange2D([%d..%d]x[%d..%d]) = [%d,%d], want [%d,%d]",
							x0, x1, y0, y1, gotMin, gotMax, wantMin, wantMax)
					}
				}
			}
		}
	}

	// Full 2D domain check.
	if lo, hi := hilbertRange2D(0, math.MaxUint32, 0, math.MaxUint32); lo != 0 || hi != math.MaxUint64 {
		t.Fatalf("full 2D range = [%d,%d], want [0,MaxUint64]", lo, hi)
	}

	// Exhaustive 3D check over all boxes in a 4x4x4 cube.
	for x0 := uint32(0); x0 < 4; x0++ {
		for x1 := x0; x1 < 4; x1++ {
			for y0 := uint32(0); y0 < 4; y0++ {
				for y1 := y0; y1 < 4; y1++ {
					for z0 := uint32(0); z0 < 4; z0++ {
						for z1 := z0; z1 < 4; z1++ {
							minC := [3]uint32{x0, y0, z0}
							maxC := [3]uint32{x1, y1, z1}
							gotMin, gotMax := hilbertRange3D(minC, maxC)
							wantMin, wantMax := uint64(math.MaxUint64), uint64(0)
							for x := x0; x <= x1; x++ {
								for y := y0; y <= y1; y++ {
									for z := z0; z <= z1; z++ {
										c := hilbertEncode3D(x, y, z)
										wantMin = min(wantMin, c)
										wantMax = max(wantMax, c)
									}
								}
							}
							if gotMin != wantMin || gotMax != wantMax {
								t.Fatalf("hilbertRange3D(%v..%v) = [%d,%d], want [%d,%d]",
									minC, maxC, gotMin, gotMax, wantMin, wantMax)
							}
						}
					}
				}
			}
		}
	}

	// Full 3D domain check.
	const max3D = uint64(1)<<63 - 1
	if lo, hi := hilbertRange3D([3]uint32{}, [3]uint32{vsk1MaxCoord3D, vsk1MaxCoord3D, vsk1MaxCoord3D}); lo != 0 || hi != max3D {
		t.Fatalf("full 3D range = [%d,%d], want [0,%d]", lo, hi, max3D)
	}

	// High-bit 3D random boxes: every sampled point must lie inside [lo, hi],
	// and point boxes must be exact.
	rng := rand.New(rand.NewSource(73))
	for range 200 {
		var minC, maxC [3]uint32
		for d := range 3 {
			a := rng.Uint32() & vsk1MaxCoord3D
			b := rng.Uint32() & vsk1MaxCoord3D
			if a > b {
				a, b = b, a
			}
			minC[d], maxC[d] = a, b
		}
		lo, hi := hilbertRange3D(minC, maxC)
		if lo > hi || hi > max3D {
			t.Fatalf("invalid 3D range [%d,%d]", lo, hi)
		}
		for range 32 {
			var p [3]uint32
			for d := range 3 {
				span := uint64(maxC[d] - minC[d])
				p[d] = minC[d] + uint32(rng.Int63n(int64(span)+1))
			}
			c := hilbertEncode3D(p[0], p[1], p[2])
			if c < lo || c > hi {
				t.Fatalf("3D point %v (code=%d) outside range [%d,%d] for box %v..%v", p, c, lo, hi, minC, maxC)
			}
		}
		if pl, ph := hilbertRange3D(minC, minC); pl != ph || pl != hilbertEncode3D(minC[0], minC[1], minC[2]) {
			t.Fatalf("3D singleton range mismatch for %v", minC)
		}
	}
}

// mortonDecode2D is the exact inverse of mortonEncode2D.
func mortonDecode2D(code uint64) (x, y uint32) {
	return mortonCompact2(code), mortonCompact2(code >> 1)
}

func mortonCompact2(x uint64) uint32 {
	x &= 0x5555555555555555
	x = (x | (x >> 1)) & 0x3333333333333333
	x = (x | (x >> 2)) & 0x0f0f0f0f0f0f0f0f
	x = (x | (x >> 4)) & 0x00ff00ff00ff00ff
	x = (x | (x >> 8)) & 0x0000ffff0000ffff
	x = (x | (x >> 16)) & 0x00000000ffffffff
	return uint32(x)
}

// mortonDecode3D is the exact inverse of mortonEncode3D over 21-bit axes.
func mortonDecode3D(code uint64) (x, y, z uint32) {
	return mortonCompact3(code), mortonCompact3(code >> 1), mortonCompact3(code >> 2)
}

func mortonCompact3(x uint64) uint32 {
	x &= 0x1249249249249249
	x = (x | (x >> 2)) & 0x10c30c30c30c30c3
	x = (x | (x >> 4)) & 0x100f00f00f00f00f
	x = (x | (x >> 8)) & 0x1f0000ff0000ff
	x = (x | (x >> 16)) & 0x1f00000000ffff
	x = (x | (x >> 32)) & vsk1MaxCoord3D
	return uint32(x)
}

// hilbertDecode2D is the exact inverse of hilbertEncode2D.
func hilbertDecode2D(d uint64) (x, y uint32) {
	for bit := range 32 {
		s := uint32(1) << uint(bit)
		t := uint32(d & 3)
		d >>= 2
		rx := 1 & (t >> 1)
		ry := 1 & (t ^ rx)
		if ry == 0 {
			if rx == 1 {
				x = (s - 1) - x
				y = (s - 1) - y
			}
			x, y = y, x
		}
		x += s * rx
		y += s * ry
	}
	return x, y
}

// hilbertDecode3D is the exact inverse of hilbertEncode3D over 21-bit axes.
func hilbertDecode3D(d uint64) (x, y, z uint32) {
	var coords [3]uint32
	for bit := range vsk1Bits3D {
		shift := uint(bit)
		coords[2] |= uint32(d&1) << shift
		coords[1] |= uint32((d>>1)&1) << shift
		coords[0] |= uint32((d>>2)&1) << shift
		d >>= 3
	}
	// Gray decode.
	t := coords[2] >> 1
	coords[2] ^= coords[1]
	coords[1] ^= coords[0]
	coords[0] ^= t
	// Undo excess work (bottom-up).
	const n = uint32(1) << vsk1Bits3D
	for q := uint32(2); q != n; q <<= 1 {
		p := q - 1
		for i := 2; i >= 0; i-- {
			if coords[i]&q != 0 {
				coords[0] ^= p
			} else {
				tt := (coords[0] ^ coords[i]) & p
				coords[0] ^= tt
				coords[i] ^= tt
			}
		}
	}
	return coords[0], coords[1], coords[2]
}
