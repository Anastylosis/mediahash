# mediahash

[![CI](https://github.com/Anastylosis/mediahash/actions/workflows/ci.yml/badge.svg)](https://github.com/Anastylosis/mediahash/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/Anastylosis/mediahash/branch/master/graph/badge.svg)](https://codecov.io/gh/Anastylosis/mediahash)
[![Go Reference](https://pkg.go.dev/badge/github.com/Anastylosis/mediahash.svg)](https://pkg.go.dev/github.com/Anastylosis/mediahash)
[![Go Report Card](https://goreportcard.com/badge/github.com/Anastylosis/mediahash)](https://goreportcard.com/report/github.com/Anastylosis/mediahash)

Fingerprints for video and image files, computed the way
[Stash](https://stashapp.cc) computes them: the same bits, without importing the
Stash module or running a Stash.

This library answers "what is this file", never "what is in it". Codecs,
resolutions and tags are another job.

## Packages

| package | what it computes |
|---|---|
| `mediahash` | All fingerprints of a file in one call, by the packages below. |
| `oshash` | The OpenSubtitles hash, with Stash's rule for small files. Reads 128 KiB. `ChunkLen` and `Sum` are for callers with their own way of reading files. |
| `checksum` | MD5 of the whole file, the third fingerprint Stash and stash-box keep. |
| `videophash` | The 64-bit perceptual hash of a video: 25 frames taken with ffmpeg, put together and hashed. |
| `imagephash` | The perceptual hash of an image. ffmpeg only for what Go cannot read, such as avif. |
| `phash` | What to do with a perceptual hash: read and write both text forms and the database form, measure the distance, group duplicates. |

```go
f := &mediahash.Fingerprinter{VideoMD5: true}
all, err := f.Video(ctx, "/videos/scene.mp4") // or f.Image
fmt.Println(all.OSHash, all.MD5, all.PHash, all.Duration)
```

With an error, `all` still has what worked. Or one at a time:

```go
osh, err := oshash.FromFile("/videos/scene.mp4")
sum, err := checksum.MD5File("/videos/scene.mp4")

h := &videophash.Hasher{
	Workers: 4, // frames at a time; the hash is the same for any number
	OnFrame: func(done, total int) { fmt.Printf("%d/%d\r", done, total) },
}
r, err := h.File(ctx, "/videos/scene.mp4")
fmt.Println(r.Hash.Hex(), r.Duration)

pic, err := new(imagephash.Hasher).File(ctx, "/pictures/cover.jpg")

other, err := phash.Parse("a2ad67d1b8c4e30f") // from Stash or stash-box
if phash.Distance(r.Hash, other) <= phash.HighAccuracy {
	// very likely the same video
}
groups := phash.Duplicates(items, phash.HighAccuracy, 1)
```

`videophash.FromFile`, `Generate` and `Duration` do the same with the paths of
ffmpeg and ffprobe as arguments and a plain `uint64`.

## Bring your own ffmpeg

`videophash` and `imagephash` run the ffmpeg you name, or the one on `PATH`.
Nothing is bundled or downloaded. The command lines are exactly Stash's, but
another ffmpeg build can decode another picture at the same time and flip bits.
To agree with one Stash instance, run the same ffmpeg as it does.

## Same as Stash

The hashes are those of **Stash v0.32**. In CI every change is compared with the
command Stash's own source has for printing hashes, on about 60 generated files, and
with what a real server stores for them.
Once a week that runs with Stash's newest release.

| Stash | difference |
|---|---|
| v0.32 | none known |
| v0.31 and older | no hash for some files, mostly `.ts`, where v0.32 seeks in another way. Set `Hasher.FastSeekOnly` for the same. |

Two cases are worth knowing before you call a difference a bug, and both are in
[docs/design.md](docs/design.md): files that give no duration, and hashes Stash
copied from another file. How to check your own library is in
[docs/testing.md](docs/testing.md).

## Status

Before 1.0: the Go API may still change between minor versions. The hashes follow
Stash, and the table above says which one. Tested on amd64 and arm64.
[Upgrading to v0.2](docs/upgrading-to-v0.2.md).

## Dependencies

`github.com/corona10/goimagehash`, the hash Stash uses, and `golang.org/x/image`
for bmp, tiff and webp.
