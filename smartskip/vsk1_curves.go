package smartskip

// VSK1 stores a 3D bounding-box key in 63 bits, 21 per axis.
const (
	vsk1Bits3D     = 21
	vsk1MaxCoord3D = (1 << vsk1Bits3D) - 1
)

// mortonEncode2D interleaves x and y (full 32-bit coordinates) into a
// strictly monotonic 64-bit Z-order code: even bits hold x, odd bits hold y.
func mortonEncode2D(x, y uint32) uint64 {
	return mortonSplit2(x) | (mortonSplit2(y) << 1)
}

func mortonSplit2(v uint32) uint64 {
	x := uint64(v)
	x = (x | (x << 16)) & 0x0000ffff0000ffff
	x = (x | (x << 8)) & 0x00ff00ff00ff00ff
	x = (x | (x << 4)) & 0x0f0f0f0f0f0f0f0f
	x = (x | (x << 2)) & 0x3333333333333333
	x = (x | (x << 1)) & 0x5555555555555555
	return x
}

// mortonEncode3D interleaves the low 21 bits of x, y, z into a 63-bit Z-order
// code: bits 3k hold x[k], 3k+1 hold y[k], 3k+2 hold z[k].
func mortonEncode3D(x, y, z uint32) uint64 {
	return mortonSplit3(x) | (mortonSplit3(y) << 1) | (mortonSplit3(z) << 2)
}

func mortonSplit3(v uint32) uint64 {
	x := uint64(v & vsk1MaxCoord3D)
	x = (x | (x << 32)) & 0x1f00000000ffff
	x = (x | (x << 16)) & 0x1f0000ff0000ff
	x = (x | (x << 8)) & 0x100f00f00f00f00f
	x = (x | (x << 4)) & 0x10c30c30c30c30c3
	x = (x | (x << 2)) & 0x1249249249249249
	return x
}

// hilbertEncode2D maps a full 32-bit coordinate pair (x, y) to its bijective
// 64-bit Hilbert curve index (order 32).
func hilbertEncode2D(x, y uint32) uint64 {
	var d uint64
	for bit := 31; bit >= 0; bit-- {
		rx := (x >> uint(bit)) & 1
		ry := (y >> uint(bit)) & 1
		d = (d << 2) | uint64((3*rx)^ry)
		if ry == 0 {
			if rx == 1 {
				mask := uint32((uint64(1) << uint(bit)) - 1)
				x = mask ^ (x & mask)
				y = mask ^ (y & mask)
			}
			x, y = y, x
		}
	}
	return d
}

// hilbertEncode3D maps 21-bit coordinates (x, y, z) to a bijective 63-bit
// 3D Hilbert curve index using Skilling's iterative Gray-code transform.
func hilbertEncode3D(x, y, z uint32) uint64 {
	coords := [3]uint32{x & vsk1MaxCoord3D, y & vsk1MaxCoord3D, z & vsk1MaxCoord3D}
	// Inverse undo (top-down).
	for q := uint32(1) << (vsk1Bits3D - 1); q > 1; q >>= 1 {
		p := q - 1
		for i := range 3 {
			if coords[i]&q != 0 {
				coords[0] ^= p
			} else {
				t := (coords[0] ^ coords[i]) & p
				coords[0] ^= t
				coords[i] ^= t
			}
		}
	}
	// Gray encode.
	coords[1] ^= coords[0]
	coords[2] ^= coords[1]
	var t uint32
	for q := uint32(1) << (vsk1Bits3D - 1); q > 1; q >>= 1 {
		if coords[2]&q != 0 {
			t ^= q - 1
		}
	}
	coords[0] ^= t
	coords[1] ^= t
	coords[2] ^= t
	// Pack transposed bits MSB-first into a 63-bit index.
	var d uint64
	for bit := vsk1Bits3D - 1; bit >= 0; bit-- {
		shift := uint(bit)
		d = (d << 3) | uint64(((coords[0]>>shift)&1)<<2|((coords[1]>>shift)&1)<<1|((coords[2]>>shift)&1))
	}
	return d
}

// hilbertRange2D returns the exact minimum and maximum 64-bit Hilbert codes
// attained by any point in the inclusive 2D box [minX..maxX] x [minY..maxY].
func hilbertRange2D(minX, maxX, minY, maxY uint32) (uint64, uint64) {
	return hilbertExtreme2D(minX, maxX, minY, maxY, false),
		hilbertExtreme2D(minX, maxX, minY, maxY, true)
}

func hilbertExtreme2D(minX, maxX, minY, maxY uint32, wantMax bool) uint64 {
	var d uint64
	for bit := 31; bit >= 0; bit-- {
		s := uint32(1) << uint(bit)
		mask := s - 1
		full := s + mask
		if minX == 0 && maxX == full && minY == 0 && maxY == full {
			shift := uint(2 * (bit + 1))
			if shift == 64 {
				if wantMax {
					return ^uint64(0)
				}
				return 0
			}
			if wantMax {
				return (d << shift) | ((uint64(1) << shift) - 1)
			}
			return d << shift
		}
		for step := range 4 {
			q := uint32(step)
			if wantMax {
				q = 3 - q
			}
			rx := (q >> 1) & 1
			ry := (q ^ rx) & 1
			qLoX := rx << uint(bit)
			qHiX := qLoX | mask
			qLoY := ry << uint(bit)
			qHiY := qLoY | mask
			if maxX < qLoX || minX > qHiX || maxY < qLoY || minY > qHiY {
				continue
			}
			nMinX := max(minX, qLoX) & mask
			nMaxX := min(maxX, qHiX) & mask
			nMinY := max(minY, qLoY) & mask
			nMaxY := min(maxY, qHiY) & mask
			if ry == 0 {
				if rx == 1 {
					nMinX, nMaxX = mask^nMaxX, mask^nMinX
					nMinY, nMaxY = mask^nMaxY, mask^nMinY
				}
				nMinX, nMaxX, nMinY, nMaxY = nMinY, nMaxY, nMinX, nMaxX
			}
			d = (d << 2) | uint64(q)
			minX, maxX, minY, maxY = nMinX, nMaxX, nMinY, nMaxY
			break
		}
	}
	return d
}

// hilbertRange3D returns the exact minimum and maximum 63-bit Hilbert codes
// attained by any point in the inclusive 21-bit 3D box [minC..maxC].
func hilbertRange3D(minC, maxC [3]uint32) (uint64, uint64) {
	return hilbertExtreme3D(minC, maxC, false),
		hilbertExtreme3D(minC, maxC, true)
}

func hilbertExtreme3D(minC, maxC [3]uint32, wantMax bool) uint64 {
	var d uint64
	var parentParity uint32
	for bit := vsk1Bits3D - 1; bit >= 0; bit-- {
		s := uint32(1) << uint(bit)
		mask := s - 1
		full := s + mask
		if minC[0] == 0 && maxC[0] == full &&
			minC[1] == 0 && maxC[1] == full &&
			minC[2] == 0 && maxC[2] == full {
			shift := uint(3 * (bit + 1))
			if wantMax {
				return (d << shift) | ((uint64(1) << shift) - 1)
			}
			return d << shift
		}
		for step := range 8 {
			h := uint32(step)
			if wantMax {
				h = 7 - h
			}
			g0 := ((h >> 2) & 1) ^ parentParity
			g1 := ((h >> 1) & 1) ^ parentParity
			g2 := (h & 1) ^ parentParity
			b := [3]uint32{g0, g1 ^ g0, g2 ^ g1}
			var nMin, nMax [3]uint32
			overlaps := true
			for i := range 3 {
				qLo := b[i] << uint(bit)
				qHi := qLo | mask
				if maxC[i] < qLo || minC[i] > qHi {
					overlaps = false
					break
				}
				nMin[i] = max(minC[i], qLo) & mask
				nMax[i] = min(maxC[i], qHi) & mask
			}
			if !overlaps {
				continue
			}
			if mask > 0 {
				for i := range 3 {
					if b[i] != 0 {
						nMin[0], nMax[0] = mask^nMax[0], mask^nMin[0]
					} else {
						nMin[0], nMax[0], nMin[i], nMax[i] = nMin[i], nMax[i], nMin[0], nMax[0]
					}
				}
			}
			d = (d << 3) | uint64(h)
			parentParity ^= g2
			minC, maxC = nMin, nMax
			break
		}
	}
	return d
}
