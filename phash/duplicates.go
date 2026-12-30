package phash

import "math"

// Item is one file to look for duplicates of.
type Item struct {
	// Key names what the file belongs to. Files with one key are never
	// duplicates of each other.
	Key  string
	Hash Hash
	// Duration in seconds; 0 when unknown.
	Duration float64
}

// Duplicates groups the keys of items whose hashes are at most distance apart,
// as Stash's duplicate checker does; at distance 0 Stash finds fewer, see
// docs/design.md. Durations may differ by maxDurationDiff seconds; an unknown one
// passes, and a negative maxDurationDiff ignores them.
//
// Groups are chains: A and C may be further apart than distance when B is near
// both. The time taken grows with the square of the number of items.
func Duplicates(items []Item, distance int, maxDurationDiff float64) [][]string {
	// next is the first item from start on that is near items[at] and not seen.
	seen := make([]bool, len(items))
	next := func(at, start int) int {
		a := items[at]
		for i := start; i < len(items); i++ {
			b := &items[i]
			if Distance(a.Hash, b.Hash) > distance || seen[i] || a.Key == b.Key {
				continue
			}
			if maxDurationDiff >= 0 && a.Duration > 0 && b.Duration > 0 && math.Abs(a.Duration-b.Duration) > maxDurationDiff {
				continue
			}
			return i
		}
		return len(items)
	}

	// Each group is walked depth first. A step remembers how far it has looked
	// instead of listing its neighbours: many equal hashes make those lists huge.
	type step struct{ at, from int }
	var groups [][]string
	for first := range items {
		if seen[first] {
			continue
		}
		seen[first] = true
		if next(first, first+1) == len(items) { // all before it are seen
			continue
		}
		keys, listed := []string{items[first].Key}, map[string]bool{items[first].Key: true}
		path := []step{{first, first + 1}}
		for len(path) > 0 {
			s := &path[len(path)-1]
			i := next(s.at, s.from)
			if i == len(items) {
				path = path[:len(path)-1]
				continue
			}
			s.from = i + 1
			seen[i] = true
			if key := items[i].Key; !listed[key] {
				listed[key] = true
				keys = append(keys, key)
			}
			path = append(path, step{i, first + 1})
		}
		groups = append(groups, keys)
	}
	return groups
}
