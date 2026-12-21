# Changelog

What changed in each release of mediahash, newest first. Breaking changes
come with before/after code in the upgrade notes where the repo has them;
how this file is kept is in [CONTRIBUTING.md](CONTRIBUTING.md#cutting-a-release).

## v0.1.0 (2026-08-31) — mediahash 0.1.0

oshash (ported from MoanSubs, Stash's small-file semantics included) and
videophash (Stash v0.31.1's 25-frame 5x5-sprite PerceptionHash, bit-exact
invocation pinned by tests, bring-your-own ffmpeg), with the ffprobe
duration helper and the TestBitExact verification harness.
