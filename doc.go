// Package mediahash fingerprints video and image files the way Stash does, so
// that the values are the same as those a Stash instance or a stash-box has. It
// answers "what is this file", never "what is in it".
//
// Fingerprinter computes everything for one file. The packages it uses are
// independent of each other:
//
//   - oshash: the OpenSubtitles hash, from both ends of a file.
//   - checksum: MD5 of the whole file.
//   - videophash: the perceptual hash of a video, with the caller's ffmpeg.
//   - imagephash: the perceptual hash of an image.
//   - phash: text and database forms of those two, distance and duplicates.
package mediahash
