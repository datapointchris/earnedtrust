// Package seededhash places a unit in [0, 1) by a hash of a seed and the unit, a draw
// that repeats. An experiment places a unit in an arm by it, and a family that earns
// trust samples its answers by it.
package seededhash

import (
	"crypto/sha256"
	"encoding/binary"
)

// Fraction is unit's place in [0, 1) under seed. A rerun of the same unit lands in the
// same place, and two seeds place units apart. SHA-256 spreads units whose names differ
// only at the end, so a prefix shared by every unit does not crowd them together.
func Fraction(seed, unit string) float64 {
	sum := sha256.Sum256([]byte(seed + "\x00" + unit))
	return float64(binary.BigEndian.Uint64(sum[:8])>>11) / (1 << 53)
}
