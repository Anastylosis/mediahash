package phash

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"runtime"
	"testing"
)

func TestForms(t *testing.T) {
	for _, tc := range []struct {
		in, hex, unpadded string
		signed            int64
	}{
		{"8a6dd732ad40cf2a", "8a6dd732ad40cf2a", "8a6dd732ad40cf2a", -8471878711358992598},
		{"0A2ad", "000000000000a2ad", "a2ad", 0xa2ad},
		{"0", "0000000000000000", "0", 0},
		{"ffffffffffffffff", "ffffffffffffffff", "ffffffffffffffff", -1},
	} {
		h, err := Parse(tc.in)
		if err != nil {
			t.Fatal(err)
		}
		if h.Hex() != tc.hex || h.Unpadded() != tc.unpadded || h.Int64() != tc.signed || FromInt64(tc.signed) != h {
			t.Errorf("%s: %s, %s, %d", tc.in, h.Hex(), h.Unpadded(), h.Int64())
		}
	}
	for _, bad := range []string{"", "xyz", "-1", "+1", "0x12", "1_2", " 12", "00000000000000001"} {
		if h, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) = %s", bad, h.Hex())
		}
	}
}

func TestJSON(t *testing.T) {
	out, err := json.Marshal(map[string]Hash{"a": 0xa2ad})
	if err != nil || string(out) != `{"a":"000000000000a2ad"}` {
		t.Fatal(string(out), err)
	}
	var h Hash
	if err := json.Unmarshal([]byte(`"a2ad"`), &h); err != nil || h != 0xa2ad {
		t.Error(h, err)
	}
	if err := json.Unmarshal([]byte(`"no"`), &h); err == nil || h != 0xa2ad {
		t.Error(h, err)
	}
}

func TestDistance(t *testing.T) {
	if d := Distance(0b1011, 0b0010); d != 2 {
		t.Error(d)
	}
	if d := Distance(0, ^Hash(0)); d != 64 {
		t.Error(d)
	}
}

func TestDuplicates(t *testing.T) {
	items := []Item{
		{"a", 0b0000, 100},
		{"b", 0b0001, 101},
		{"c", 0b0011, 102}, // near b, not a
		{"d", 0b0000, 500},
		{"e", 0b0000, 0}, // unknown duration fits everything
		{"f", 0xff00, 100},
		{"f", 0xff00, 100}, // two files of one key
	}
	for _, tc := range []struct {
		distance int
		seconds  float64
		want     [][]string
	}{
		{0, 5, [][]string{{"a", "e", "d"}}},
		{1, 1, [][]string{{"a", "b", "c", "e", "d"}}},
		{0, -1, [][]string{{"a", "d", "e"}}},
		{0, 0, [][]string{{"a", "e", "d"}}},
	} {
		if got := Duplicates(items, tc.distance, tc.seconds); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("distance %d, %v s: %v, want %v", tc.distance, tc.seconds, got, tc.want)
		}
	}
	if got := Duplicates(nil, 4, 1); got != nil {
		t.Error(got)
	}
}

func BenchmarkDuplicates(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	items := make([]Item, 10000)
	for i := range items {
		items[i] = Item{string(rune(i)), Hash(rng.Uint64()), float64(rng.Intn(3000))}
	}
	for b.Loop() {
		Duplicates(items, MediumAccuracy, 1)
	}
}

// Black videos all have one hash. Their pairs must not be kept.
func TestDuplicates_ManyEqual(t *testing.T) {
	items := make([]Item, 3000)
	for i := range items {
		items[i] = Item{Key: string(rune('a' + i))}
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := Duplicates(items, 0, 1)
	runtime.ReadMemStats(&after)
	if len(got) != 1 || len(got[0]) != len(items) || got[0][2999] != items[2999].Key {
		t.Errorf("%d groups", len(got))
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 10<<20 {
		t.Errorf("%d MiB for %d items", used>>20, len(items))
	}
}
