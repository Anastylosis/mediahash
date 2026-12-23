package mediahash_test

import (
	"context"
	"fmt"
	"log"

	"github.com/Anastylosis/mediahash"
	"github.com/Anastylosis/mediahash/oshash"
	"github.com/Anastylosis/mediahash/phash"
)

func Example() {
	f := &mediahash.Fingerprinter{VideoMD5: true}
	all, err := f.Video(context.Background(), "/videos/scene.mp4")
	if err != nil {
		log.Print(err) // all still has what worked
	}
	fmt.Println(all.OSHash, all.MD5, all.Duration)
	if all.PHash != nil { // 0 is a hash too
		fmt.Println(all.PHash.Hex())
	}
}

func Example_distance() {
	fromStash, _ := phash.Parse("2ad67d1b8c4e30f") // Stash leaves out leading zeros
	fromStashBox, _ := phash.Parse("02ad67d1b8c4e30c")
	fmt.Println(fromStash.Hex(), phash.Distance(fromStash, fromStashBox) <= phash.HighAccuracy)
	// Output: 02ad67d1b8c4e30f true
}

func Example_duplicates() {
	fmt.Println(phash.Duplicates([]phash.Item{
		{Key: "a", Hash: 0xff00, Duration: 600},
		{Key: "b", Hash: 0xff01, Duration: 600.4},
		{Key: "c", Hash: 0xff01, Duration: 900},
	}, phash.HighAccuracy, 1))
	// Output: [[a b]]
}

// A file read over a network needs only its two ends.
func Example_oshash() {
	file := make([]byte, 100000)
	size := int64(len(file))
	n, _ := oshash.ChunkLen(size)
	hash, _ := oshash.Sum(size, file[:n], file[size-int64(n):])
	fmt.Println(n, hash)
	// Output: 65536 00000000000186a0
}
