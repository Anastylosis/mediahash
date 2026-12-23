// Package phash holds the 64-bit perceptual hash that videophash and imagephash
// compute: its text and database forms, distance and grouping.
package phash

import (
	"fmt"
	"math/bits"
	"strconv"
)

// Hash is a perceptual hash. Compare two with Distance, never as text: Stash
// writes it without leading zeros and stash-box with them.
//
// It has no String method on purpose: fmt's %x would then print the text's
// bytes instead of the number.
type Hash uint64

// The largest distances Stash's duplicate checker allows, by how sure it is of a
// match.
const (
	Exact          = 0
	HighAccuracy   = 4
	MediumAccuracy = 8
	LowAccuracy    = 10
)

// Parse reads 1 to 16 hex digits, with or without leading zeros.
func Parse(s string) (Hash, error) {
	if len(s) > 16 {
		return 0, fmt.Errorf("phash: %q is longer than 16 hex digits", s)
	}
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("phash: %q is not 1 to 16 hex digits", s)
	}
	return Hash(v), nil
}

// FromInt64 reads the signed form that Stash and stash-box keep in a database.
func FromInt64(v int64) Hash { return Hash(uint64(v)) }

// Int64 is the same bits as a signed number, for a database column.
func (h Hash) Int64() int64 { return int64(uint64(h)) }

// Hex is the hash as 16 digits, as stash-box writes it.
func (h Hash) Hex() string { return fmt.Sprintf("%016x", uint64(h)) }

// Unpadded is the hash without leading zeros, as Stash writes it.
func (h Hash) Unpadded() string { return strconv.FormatUint(uint64(h), 16) }

// MarshalText gives the 16 digits of Hex.
func (h Hash) MarshalText() ([]byte, error) { return []byte(h.Hex()), nil }

// UnmarshalText reads what Parse reads.
func (h *Hash) UnmarshalText(text []byte) error {
	v, err := Parse(string(text))
	if err != nil {
		return err
	}
	*h = v
	return nil
}

// Distance is the number of bits that differ: 0 for the same picture, about 32
// for unrelated ones.
func Distance(a, b Hash) int { return bits.OnesCount64(uint64(a ^ b)) }
