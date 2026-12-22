package media

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"sync"
	"testing"
	"time"
)

// TestPicturesReadAtOnce: pictures sent together are read a few at a
// time, so many large ones cannot take the server's memory at once; all
// of them are still read.
func TestPicturesReadAtOnce(t *testing.T) {
	const side, senders = 1000, 8
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, side, side))); err != nil {
		t.Fatal(err)
	}
	// Room for two of these pictures at once.
	old := imageGate
	imageGate = newPixelGate(2 * side * side)
	var mu sync.Mutex
	reading, most := 0, 0
	whileReading = func(pixels int) {
		mu.Lock()
		reading += pixels
		most = max(most, reading)
		mu.Unlock()
		time.Sleep(30 * time.Millisecond)
		mu.Lock()
		reading -= pixels
		mu.Unlock()
	}
	t.Cleanup(func() { imageGate, whileReading = old, nil })

	var wg sync.WaitGroup
	errs := make([]error, senders)
	for i := range senders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				_, errs[i] = processImage(context.Background(), buf.Bytes())
			} else {
				_, errs[i] = CleanLinkImage(context.Background(), buf.Bytes())
			}
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("picture %d: %v", i, err)
		}
	}
	if most > 2*side*side {
		t.Errorf("%d pixels were being read at once; the most allowed is %d", most, 2*side*side)
	}
}

// TestPictureLargerThanTheRoom: a picture of more pixels than the room
// for all of them is still read, alone.
func TestPictureLargerThanTheRoom(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 200, 200))); err != nil {
		t.Fatal(err)
	}
	old := imageGate
	imageGate = newPixelGate(100)
	t.Cleanup(func() { imageGate = old })
	done := make(chan error, 1)
	go func() {
		_, err := processImage(context.Background(), buf.Bytes())
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the picture was never read")
	}
}

// bits writes fields least significant bit first, as a lossless WebP
// packs them.
type bits struct {
	out []byte
	cur uint64
	n   uint
}

func (b *bits) put(v uint64, width uint) {
	b.cur |= v << b.n
	for b.n += width; b.n >= 8; b.n -= 8 {
		b.out = append(b.out, byte(b.cur))
		b.cur >>= 8
	}
}

// riffChunk is a RIFF chunk: its name, its length, its body, padded even.
func riffChunk(name string, body []byte) []byte {
	out := append([]byte(name), byte(len(body)), byte(len(body)>>8), byte(len(body)>>16), byte(len(body)>>24))
	out = append(out, body...)
	if len(body)%2 == 1 {
		out = append(out, 0)
	}
	return out
}

// TestWebPHeaderMustMatchItsPicture: a WebP whose first header says one
// pixel, over a picture that says 16,384 by 16,384 for itself, is refused
// and never decoded at the size the header hid.
func TestWebPHeaderMustMatchItsPicture(t *testing.T) {
	// A lossless picture of one colour: its size, then five one-symbol
	// codes, so no pixel takes a bit.
	var b bits
	b.put(0x2f, 8)
	b.put(16384-1, 14)
	b.put(16384-1, 14)
	b.put(0, 1) // no alpha
	b.put(0, 3) // version
	b.put(0, 3) // no transform, no colour cache, one group of codes
	for range 5 {
		b.put(1, 4) // a simple code of one symbol, 0
	}
	b.put(0, 8)
	// The extended header: no flags, a canvas of 1 by 1.
	file := riffChunk("RIFF", append(append([]byte("WEBP"), riffChunk("VP8X", make([]byte, 10))...), riffChunk("VP8L", b.out)...))
	cfg, format, err := image.DecodeConfig(bytes.NewReader(file))
	if err != nil || format != "webp" || cfg.Width != 1 || cfg.Height != 1 {
		t.Fatalf("the file's header: %d by %d %s, %v", cfg.Width, cfg.Height, format, err)
	}
	if _, err := processImage(context.Background(), file); err == nil {
		t.Fatal("a WebP whose header hides its picture's size was read")
	}
	if _, err := CleanLinkImage(context.Background(), file); err == nil {
		t.Fatal("a link's WebP whose header hides its picture's size was read")
	}
}
