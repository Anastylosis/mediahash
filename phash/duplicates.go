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
// as Stash's duplicate checker does. Durations may differ by maxDurationDiff
// seconds; an unknown one passes, and a negative maxDurationDiff ignores them.
//
// Groups are chains: A and C may be further apart than distance when B is near
// both. The time taken grows with the square of the number of items.
func Duplicates(items []Item, distance int, maxDurationDiff float64) [][]string {
	near := make([][]int, len(items))
	for i, a := range items {
		for j := i + 1; j < len(items); j++ {
			b := items[j]
			if Distance(a.Hash, b.Hash) > distance || a.Key == b.Key {
				continue
			}
			if maxDurationDiff >= 0 && a.Duration > 0 && b.Duration > 0 && math.Abs(a.Duration-b.Duration) > maxDurationDiff {
				continue
			}
			near[i], near[j] = append(near[i], j), append(near[j], i)
		}
	}

	var groups [][]string
	seen := make([]bool, len(items))
	for i := range items {
		if seen[i] || len(near[i]) == 0 {
			continue
		}
		var keys []string
		listed := map[string]bool{}
		for todo := []int{i}; len(todo) > 0; {
			at := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if seen[at] {
				continue
			}
			seen[at] = true
			if key := items[at].Key; !listed[key] {
				listed[key] = true
				keys = append(keys, key)
			}
			for k := len(near[at]) - 1; k >= 0; k-- {
				todo = append(todo, near[at][k])
			}
		}
		groups = append(groups, keys)
	}
	return groups
}
