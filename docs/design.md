# How the hashes are made

## Video

What Stash v0.32 does, and this library with it:

1. ffprobe gives the container's duration, rounded to two decimals.
2. 25 times are spread over the middle 90% of it. The sums are done
   in the same order as in Stash, since another order can round differently.
3. ffmpeg takes one frame at each, 160 pixels wide, as bmp. `-ss` goes before the
   input, which is quick and may miss.
4. When a frame fails, it is taken again with `-ss` after the input, which is slow
   and exact, and **all frames after it** the same way. The two ways can give
   different pictures, so the switch has to come at the same frame.
5. The frames go onto a 5×5 canvas whose cells have the first frame's size. A larger
   frame reaches into its neighbour, and the next one covers it.
6. goimagehash makes 64 bits of it.

With several workers the quick frames are taken side by side. If any fail, the first
of them decides where the exact way begins, and everything from there on is taken
again.

## Where Stash and this library part

- **No duration.** For a file that gives none (a piped mkv, raw h264) Stash counts 0
  and stores a hash of the first frame 25 times over. Every video that starts with a
  black frame gets much the same one. `Duration` and `File` return `ErrNoDuration`;
  `Generate` with 0 gives Stash's value to a caller who wants it.
- **Copied hashes.** Stash gives a file the phash of another with the same oshash
  instead of computing it. A stored value may come from another ffmpeg or version.
- **gif, animated png and tiff files.** Stash treats these as clips when they lie on
  disk, and stores no image hash for them. `imagephash` gives the hash they would have,
  the one Stash stores for a gif inside a zip.
- **webp.** Stash's server reads it in Go, and so does `imagephash`. Stash's `phasher`
  command goes through ffmpeg.
- **Limits.** A frame taller than 8192 pixels (at 160 wide) and an image of more than
  268 million pixels (`Hasher.MaxPixels`) are refused. Stash has no limit, and a file of a few kilobytes
  can ask for gigabytes: a pixel takes up to 16 bytes.
- **`%d` in an image's name.** ffmpeg takes `a%d.avif` for a numbered series and reads
  `a1.avif`, in Stash as well. It concerns only images Go does not read.
- **Processors.** On arm64 floats can differ in the last place, as they do between two
  Stash servers. A bit flips only when a value lies on the edge.

A video that ends before its file does, or has fewer than about 25 frames, has no hash
in Stash either: `ErrNoFrame`.

## Images

gif, jpeg, png, webp, bmp and tiff are read in Go, everything else through ffmpeg. The
list is fixed rather than taken from `image.Decode`, because any package in a program
can add a decoder to that one.

## oshash

For files of 64 KiB and more this is the OpenSubtitles "moviehash". Smaller ones, which
OpenSubtitles refuses, use Stash's rule: read the size rounded down to a multiple of 8
from each end. A program that rounds in another way agrees on every large file and none
of these, so use `ChunkLen`.

## Duplicates

`phash.Duplicates` groups as the function in Stash that looks for duplicates does, in
the order of the items. Stash passes them the largest file first and sorts the groups by path.

At distance 0 Stash asks its database instead, which finds fewer: it compares each file
only with the longest of the same hash, leaves out those of unknown length, and gives one
group for a hash. Of four files with one hash that last 100, 100, 500 and 500 seconds
Stash shows the last two, `Duplicates` both pairs.

Its levels are 0, 4, 8 and 10 bits. Groups are chains, so with a large distance two
members can have little in common. Ten thousand files take about a twentieth of a
second, and ten times as many a hundred times as long.
