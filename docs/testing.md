# Testing

`go test ./...` needs no network. Most video tests run on a stand-in for ffmpeg: the
test binary itself, which draws frames and fails on demand. The hashes they expect come
from Stash's own code run on the same stand-in.

## Against Stash

Stash's source has a command, `phasher`, that prints a file's hash with the real code.
`TestParityWithStash` compares with it. Both use the ffmpeg on `PATH`, so any version
will do:

```sh
git clone --depth 1 --branch v0.32.1 https://github.com/stashapp/stash
(cd stash && go build -o /tmp/phasher ./cmd/phasher)
testdata/gen-clips.sh /tmp/clips
MEDIAHASH_PHASHER=/tmp/phasher MEDIAHASH_CLIPS=/tmp/clips go test -v -run Parity .
```

It takes under a minute. CI does it for every push, and weekly with Stash's newest
release: when that run fails, Stash has changed how it hashes.

Stash is AGPL and this library GPL, so none of its code may be copied here, tests
included.

## Against a server

`testdata/stash-server.sh` starts a Stash in docker, lets it scan a folder, and compares
all it stored: oshash, MD5, and the perceptual hashes of videos and images. The
comparison runs inside the container, with the server's own ffmpeg.

```sh
testdata/stash-server.sh /tmp/clips                          # Stash v0.32.1
testdata/stash-server.sh /tmp/clips stashapp/stash:latest
```

The folder is only read, and may be one of your own. The container is removed at the
end.

## Against your own library

`TestBitExact` takes a list of files and the hashes your Stash has for them, one
`<phash hex><TAB><absolute path>` per line:

```sh
MEDIAHASH_VERIFY_MANIFEST=/path/to/manifest.tsv \
MEDIAHASH_FFMPEG=/path/to/ffmpeg \
MEDIAHASH_FFPROBE=/path/to/ffprobe \
go test ./videophash -run TestBitExact -v
```

Use the ffmpeg your Stash does, and files in several containers. One or two bits of
difference mean another ffmpeg; tens mean another file, or a hash Stash copied (see
[design.md](design.md)).
