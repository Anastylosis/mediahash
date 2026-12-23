package mediahash_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/Anastylosis/mediahash/checksum"
	"github.com/Anastylosis/mediahash/imagephash"
	"github.com/Anastylosis/mediahash/oshash"
	"github.com/Anastylosis/mediahash/phash"
	"github.com/Anastylosis/mediahash/videophash"
)

type storedFile struct {
	Path         string
	Fingerprints []struct{ Type, Value string }
}

// TestParityWithServer compares with what a Stash server stored for its files.
// It runs beside the server, see testdata/stash-server.sh.
func TestParityWithServer(t *testing.T) {
	url := os.Getenv("MEDIAHASH_STASH_URL")
	if url == "" {
		t.Skip("MEDIAHASH_STASH_URL not set")
	}
	query, err := json.Marshal(map[string]string{"query": `{
		findScenes(filter: {per_page: -1}) { scenes { files { path fingerprints { type value } } } }
		findImages(filter: {per_page: -1}) { images { visual_files { ... on ImageFile { path fingerprints { type value } } } } }
	}`})
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.Post(url, "application/json", bytes.NewReader(query))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var out struct {
		Errors []struct{ Message string }
		Data   struct {
			FindScenes struct {
				Scenes []struct{ Files []storedFile }
			}
			FindImages struct {
				Images []struct {
					Files []storedFile `json:"visual_files"`
				}
			}
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || len(out.Errors) > 0 {
		t.Fatalf("%v %v", err, out.Errors)
	}
	var videos, images, hashed int
	for _, s := range out.Data.FindScenes.Scenes {
		for _, f := range s.Files {
			videos++
			hashed += compareStored(t, f, videoHash)
		}
	}
	for _, i := range out.Data.FindImages.Images {
		for _, f := range i.Files {
			if f.Path == "" {
				continue // a clip among the images
			}
			images++
			hashed += compareStored(t, f, new(imagephash.Hasher).File)
		}
	}
	if videos+images == 0 {
		t.Fatal("the server has no files")
	}
	t.Logf("%d videos and %d images, %d with a perceptual hash", videos, images, hashed)
}

func videoHash(ctx context.Context, path string) (phash.Hash, error) {
	h := &videophash.Hasher{Workers: 4}
	d, err := h.Duration(ctx, path)
	if err != nil {
		d = 0 // as Stash takes it
	}
	r, err := h.Generate(ctx, path, d)
	return r.Hash, err
}

func compareStored(t *testing.T, f storedFile, perceptual func(context.Context, string) (phash.Hash, error)) (hashed int) {
	stored := map[string]string{}
	for _, fp := range f.Fingerprints {
		stored[fp.Type] = fp.Value
	}
	if want := stored["oshash"]; want != "" {
		if got, err := oshash.FromFile(f.Path); got != want {
			t.Errorf("%s: oshash %s (%v), Stash has %s", f.Path, got, err, want)
		}
	}
	if want := stored["md5"]; want != "" {
		if got, err := checksum.MD5File(f.Path); got != want {
			t.Errorf("%s: md5 %s (%v), Stash has %s", f.Path, got, err, want)
		}
	}
	got, err := perceptual(context.Background(), f.Path)
	want := stored["phash"]
	switch {
	case want == "" && err != nil:
		t.Logf("%s: no phash on either side", f.Path)
		return 0
	case want == "" || err != nil:
		t.Errorf("%s: phash %s (%v), Stash has %q", f.Path, got.Hex(), err, want)
		return 0
	}
	if stash, err := phash.Parse(want); err != nil || stash != got {
		t.Errorf("%s: phash %s, Stash has %s (%v)", f.Path, got.Hex(), want, err)
	}
	t.Logf("%s: %s", f.Path, want)
	return 1
}
