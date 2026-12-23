# Upgrading to v0.2

Nothing was removed, and code for v0.1 compiles unchanged. What it does is a little
different:

- **Some files get a hash that had none**, mostly `.ts`, as in Stash v0.32. To agree
  with an older Stash, use `videophash.Hasher{FastSeekOnly: true}`.
- **A negative, infinite or missing duration is an error** (`ErrNoDuration`). v0.1 gave
  a hash that looked real. Hashes stored for files without a duration are worth
  computing again.
- **`oshash.Compute` returns `io.ErrUnexpectedEOF`** when the reader holds less than the
  size it was given. It was `io.EOF`.

## Worth using

- `videophash.Hasher` with `Workers`: four frames at a time are about three times as
  fast, with the same hash. When you already hash several videos at once, leave it.
- `Hasher.OnFrame` for progress, instead of wrapping ffmpeg.
- `phash.Parse` reads both ways Stash and stash-box write a hash, and `phash.Distance`
  and `phash.Duplicates` compare them.
