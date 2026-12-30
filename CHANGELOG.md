# Changelog

What changed in each release of mediahash, newest first. Breaking changes
come with before/after code in the upgrade notes where the repo has them;
how this file is kept is in [CONTRIBUTING.md](CONTRIBUTING.md#cutting-a-release).

## v0.3.1 (2026-12-30) — two wrong hashes, and MIT

No correct hash has changed, and the API is the same.

- **Fixed: wrong hash without an error.** An image without pixels, such as a broken bmp
  of 0 by 0, got a hash made from the image before it. It is an error now
- **Fixed: hash of another file.** A path with `..` after a symlink (`link/../a.mp4`) gave
  the video hash of a different file than the oshash
- `Fingerprinter.Video` keeps the duration when only the frames fail
- `imagephash`: `MaxPixels` counted bytes instead of pixels for images read by
  ffmpeg, and a very large value refused them all
- `imagephash`: an error while reading is returned as such, no longer as `ErrFormat`
- An ffmpeg wrapper script that leaves a child process behind no longer fails the frame
- `phash.Duplicates` is faster, and many files with one hash no longer take memory by the
  square of their number: 5,000 took over a gigabyte
- The license is MIT. Releases up to v0.3.0 stay under the GPL

## v0.3.0 (2026-12-23) — all fingerprints in one call

- `mediahash.Fingerprinter`: `Video` and `Image` give the oshash, MD5 and perceptual
  hash Stash keeps for a file. With an error, those that worked are still returned
- No hash has changed

## v0.2.0 (2026-12-23) — Stash v0.32, images, MD5, duplicates

- **Same as Stash v0.32.** Files where the quick seek finds no frame, mostly `.ts`,
  had no hash here since Stash v0.32 gives them one. `Hasher.FastSeekOnly` keeps to
  what v0.31 did
- `videophash.Hasher`: several frames at a time, about three times as fast with four,
  and progress through `OnFrame`
- New package `phash`: both text forms, the database form, distance, Stash's four
  levels and `Duplicates`, which groups as Stash's duplicate checker does
- New package `imagephash`: the hash Stash stores for images
- New package `checksum`: MD5
- `oshash`: `ChunkLen` and `Sum` for callers that read files their own way,
  `FromBytes`, `Parse`, `ErrTooSmall`
- **Changed:** a file without a duration, or with zero, negative or no number, is
  `ErrNoDuration`. Zero was accepted before and gave the first frame's hash;
  `Generate` still takes 0 when asked to
- A reader shorter than the size given to `oshash.Compute` is `io.ErrUnexpectedEOF`, no
  longer `io.EOF`
- Fixed: a cancelled context ends the work at once, also behind a wrapper script, and
  is what the error says
- Fixed: relative paths that look like an option or a protocol (`-a.mp4`, `a:b.mp4`)
- Fixed: files whose frames change height more than once
- `ErrNoFrame` says that the video ends before the file does. A frame more than 51
  times as tall as wide is refused

## v0.1.0 (2026-08-31) — mediahash 0.1.0

oshash (ported from MoanSubs, Stash's small-file semantics included) and
videophash (Stash v0.31.1's 25-frame 5x5-sprite PerceptionHash, bit-exact
invocation pinned by tests, bring-your-own ffmpeg), with the ffprobe
duration helper and the TestBitExact verification harness.
