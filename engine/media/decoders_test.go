package media

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"go/parser"
	"go/token"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// A picture is read by the decoder this package names for its type, not
// by whichever decoder a program happens to register first: no file here
// registers a decoder for the standard library to choose from, and none
// asks it to choose.
func TestPicturesAreReadByNamedDecoders(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if imp.Name != nil && imp.Name.Name == "_" && strings.Contains(path, "image") {
				t.Errorf("%s registers the decoder %s by a blank import: which decoder reads a picture would then go by the order of imports", name, path)
			}
		}
		for _, call := range []string{"image.Decode(", "image.DecodeConfig("} {
			if bytes.Contains(src, []byte(call)) {
				t.Errorf("%s calls %s, which reads with whichever decoder was registered first", name, strings.TrimSuffix(call, "("))
			}
		}
	}
}

// A decoder that reads a picture larger than its header said (as some
// read a WebP whose first header says one pixel) is not believed: the
// picture is refused, whatever decoder is named.
func TestAPictureLargerThanItsHeaderIsRefused(t *testing.T) {
	old := pictureDecoders["image/webp"]
	pictureDecoders["image/webp"] = pictureDecoder{format: "webp", config: old.config,
		decode: func([]byte) (image.Image, error) { return image.NewNRGBA(image.Rect(0, 0, 4000, 4000)), nil }}
	t.Cleanup(func() { pictureDecoders["image/webp"] = old })
	onePixel := mustBase64(t, "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if _, err := processImage(context.Background(), onePixel); !errors.Is(err, ErrImage) {
		t.Fatalf("a picture of 16 million pixels under a header of one: %v", err)
	}
	if _, err := CleanLinkImage(context.Background(), onePixel); !errors.Is(err, ErrImage) {
		t.Fatalf("a link's picture of 16 million pixels under a header of one: %v", err)
	}
}

// An upload whose request has gone leaves the queue for the pixel room:
// it is answered at once and never decoded.
func TestACancelledUploadLeavesTheQueue(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 50, 50))); err != nil {
		t.Fatal(err)
	}
	old := imageGate
	imageGate = newPixelGate(100)
	// Another picture has all the room.
	if err := imageGate.sem.Acquire(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	read := make(chan struct{}, 1)
	whileReading = func(int) { read <- struct{}{} }
	t.Cleanup(func() { imageGate, whileReading = old, nil })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := (&Service{}).PutImage(ctx, uuid.New(), buf.Bytes())
		done <- err
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("a cancelled upload: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a cancelled upload still waits for its turn to be decoded")
	}
	select {
	case <-read:
		t.Error("a cancelled upload was decoded")
	default:
	}
}

func mustBase64(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
