package voice_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/voice"
)

func TestOggDuration(t *testing.T) {
	for _, secs := range []int{1, 12, 59, 61, 300} {
		d, ok := voice.OggDuration(voice.TestOgg(secs, 0))
		if !ok || d != time.Duration(secs)*time.Second {
			t.Errorf("%ds: %v %v", secs, d, ok)
		}
	}
	for _, bad := range [][]byte{nil, []byte("not ogg at all, but long enough to look"), []byte("OggS")} {
		if _, ok := voice.OggDuration(bad); ok {
			t.Errorf("%q read as Ogg", bad)
		}
	}
	// A stream that ends on a page claiming one second, after two minutes
	// of audio, is two minutes long (security review R5).
	page := func(granule uint64) []byte {
		h := make([]byte, 28)
		copy(h, "OggS")
		binary.LittleEndian.PutUint64(h[6:], granule)
		binary.LittleEndian.PutUint32(h[14:], 7) // the stream's serial, as TestOgg's
		h[26], h[27] = 1, 2
		return append(h, 0xfc, 0xff)
	}
	// Since the review of VF2 a granule going back within a stream is not
	// a recording taken at all.
	short := append(voice.TestOgg(120, 0), page(48000+312)...)
	if d, ok := voice.OggDuration(short); ok {
		t.Errorf("a short last page read as %v", d)
	}
	if _, err := voice.Check(voice.Audio{Data: short, MimeType: "audio/ogg"}, voice.Limits{MaxDuration: 60 * time.Second}); err == nil {
		t.Errorf("a short last page passed")
	}
	// A Vorbis header claiming an absurd sample rate (which would shrink
	// the duration) is not taken.
	vorbis := make([]byte, 30)
	copy(vorbis, "\x01vorbis")
	binary.LittleEndian.PutUint32(vorbis[12:], 4_000_000_000)
	odd := append(append(page(0)[:28], vorbis...), page(600*48000)...)
	if d, ok := voice.OggDuration(odd); ok {
		t.Errorf("an absurd sample rate read as %v", d)
	}
}

func TestCheckLimits(t *testing.T) {
	l := voice.Limits{MaxBytes: 4096, MaxDuration: 30 * time.Second}
	if d, err := voice.Check(voice.Audio{Data: voice.TestOgg(20, 0), MimeType: "audio/ogg; codecs=opus"}, l); err != nil || d != 20*time.Second {
		t.Fatalf("20s: %v %v", d, err)
	}
	if _, err := voice.Check(voice.Audio{Data: voice.TestOgg(31, 0), MimeType: "audio/ogg; codecs=opus"}, l); !errors.Is(err, voice.ErrTooLong) {
		t.Errorf("31s: %v", err)
	}
	if _, err := voice.Check(voice.Audio{Data: voice.TestOgg(5, 5000), MimeType: "audio/ogg"}, l); !errors.Is(err, voice.ErrTooLarge) {
		t.Errorf("large: %v", err)
	}
	if _, err := voice.Check(voice.Audio{Data: []byte("x"), MimeType: "image/jpeg"}, l); !errors.Is(err, voice.ErrUnsupported) {
		t.Errorf("image: %v", err)
	}
	if _, err := voice.Check(voice.Audio{Data: []byte("garbage, not an ogg stream at all...."), MimeType: "audio/ogg"}, l); !errors.Is(err, voice.ErrUnsupported) {
		t.Errorf("garbage ogg: %v", err)
	}
	// Every container is measured (VF2 vf-chat-voice): bytes whose length
	// cannot be read are refused, never held to the size cap only.
	if _, err := voice.Check(voice.Audio{Data: []byte("ID3 mp3 bytes"), MimeType: "audio/mpeg"}, l); !errors.Is(err, voice.ErrUnsupported) {
		t.Errorf("mp3 with no frame: %v", err)
	}
	if d, err := voice.Check(voice.Audio{Data: voice.TestWebM(20, 0), MimeType: "audio/webm"}, l); err != nil || d != 20*time.Second {
		t.Errorf("a 20 s WebM: %v %v", d, err)
	}
	if _, err := voice.Check(voice.Audio{Data: voice.TestWebM(40, 0), MimeType: "audio/webm"}, l); !errors.Is(err, voice.ErrTooLong) {
		t.Errorf("a 40 s WebM over 30 s: %v", err)
	}
}

func TestConfigFromEnv(t *testing.T) {
	env := func(kv ...string) func(string) (string, bool) {
		m := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
	}
	c, err := voice.ConfigFromEnv(env())
	if err != nil || c.Provider != "" {
		t.Fatalf("default is off: %+v %v", c, err)
	}
	if _, err := voice.ConfigFromEnv(env("TASKIEM_TRANSCRIBE_PROVIDER", "openai")); err == nil {
		t.Error("openai without a key accepted")
	}
	c, err = voice.ConfigFromEnv(env("TASKIEM_TRANSCRIBE_PROVIDER", "openai", "TASKIEM_TRANSCRIBE_API_KEY", "k", "TASKIEM_TRANSCRIBE_MAX_SECONDS", "45"))
	if err != nil || c.Model != voice.DefaultOpenAIModel || c.Limits.MaxDuration != 45*time.Second || c.Limits.MaxBytes != voice.DefaultMaxBytes || c.Retention != voice.DefaultRetention {
		t.Fatalf("openai: %+v %v", c, err)
	}
	for _, bad := range [][]string{{"TASKIEM_TRANSCRIBE_PROVIDER", "whisperer"}, {"TASKIEM_TRANSCRIBE_PROVIDER", "fake", "TASKIEM_TRANSCRIBE_MAX_SECONDS", "900"},
		{"TASKIEM_TRANSCRIBE_PROVIDER", "fake", "TASKIEM_TRANSCRIBE_MAX_BYTES", "999999999"}, {"TASKIEM_TRANSCRIBE_PROVIDER", "fake", "TASKIEM_TRANSCRIBE_RETENTION", "5m"}} {
		if _, err := voice.ConfigFromEnv(env(bad...)); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestOpenAITranscribe(t *testing.T) {
	var got struct {
		auth, model, lang, format, filename, ctype string
		size                                       int
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/audio/transcriptions" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		got.auth, got.model, got.lang, got.format = r.Header.Get("Authorization"), r.FormValue("model"), r.FormValue("language"), r.FormValue("response_format")
		f, fh, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		b, _ := io.ReadAll(f)
		got.filename, got.ctype, got.size = fh.Filename, fh.Header.Get("Content-Type"), len(b)
		if got.lang == "ha" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"message":"secret details of the request","type":"rate_limit","code":"x"}}`)
			return
		}
		_, _ = io.WriteString(w, `{"text":"  abeg run payroll  ","languages":[{"code":"en"}]}`)
	}))
	defer srv.Close()
	o := &voice.OpenAI{BaseURL: srv.URL, APIKey: "sk-test", HTTP: srv.Client()}
	data := voice.TestOgg(3, 0)
	tr, err := o.Transcribe(context.Background(), voice.Audio{Data: data, MimeType: "audio/ogg; codecs=opus", Language: "yo"})
	if err != nil || tr.Text != "abeg run payroll" || tr.Language != "en" {
		t.Fatalf("%+v %v", tr, err)
	}
	if got.auth != "Bearer sk-test" || got.model != "whisper-1" || got.lang != "yo" || got.format != "json" || got.filename != "voice.ogg" ||
		got.ctype != "audio/ogg" || got.size != len(data) {
		t.Fatalf("request: %+v", got)
	}
	// Errors keep the kind, never the provider's message.
	_, err = o.Transcribe(context.Background(), voice.Audio{Data: data, MimeType: "audio/ogg", Language: "ha"})
	if err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), "rate_limit") {
		t.Fatalf("error: %v", err)
	}
	if _, err := o.Transcribe(context.Background(), voice.Audio{Data: data, MimeType: "video/mp4"}); !errors.Is(err, voice.ErrUnsupported) {
		t.Fatalf("video: %v", err)
	}
}

// m4aOf is an M4A whose movie header says movie long and whose sound
// track's media header says track long, both at a 1,000 timescale.
func m4aOf(movie, track time.Duration) []byte {
	box := func(typ string, payload []byte) []byte {
		out := binary.BigEndian.AppendUint32(nil, uint32(8+len(payload)))
		return append(append(out, typ...), payload...)
	}
	header := func(d time.Duration, n int) []byte {
		b := make([]byte, n)
		binary.BigEndian.PutUint32(b[12:16], 1000)
		binary.BigEndian.PutUint32(b[16:20], uint32(d/time.Millisecond))
		return b
	}
	mdia := box("mdia", box("mdhd", header(track, 24)))
	moov := box("moov", append(box("mvhd", header(movie, 100)), box("trak", mdia)...))
	return append(append(box("ftyp", []byte("M4A \x00\x00\x02\x00M4A isom")), moov...), box("mdat", bytes.Repeat([]byte{0x21}, 64))...)
}

func TestMP4Duration(t *testing.T) {
	d, ok := voice.MP4Duration(m4aOf(12*time.Second, 12500*time.Millisecond))
	if !ok || d != 12500*time.Millisecond {
		t.Fatalf("voice.MP4Duration = %v, %v; want the longer header, 12.5s", d, ok)
	}
	// A movie header claiming a second over a long track: the track's.
	if d, _ := voice.MP4Duration(m4aOf(time.Second, 90*time.Second)); d != 90*time.Second {
		t.Fatalf("voice.MP4Duration = %v; want 90s", d)
	}
	if _, ok := voice.MP4Duration([]byte("not an mp4 at all")); ok {
		t.Fatal("read a length from no header")
	}
	lim := voice.Limits{MaxBytes: 1 << 20, MaxDuration: 60 * time.Second}
	if _, err := voice.Check(voice.Audio{Data: m4aOf(30*time.Second, 30*time.Second), MimeType: "audio/mp4"}, lim); err != nil {
		t.Fatalf("a 30-second M4A: %v", err)
	}
	if _, err := voice.Check(voice.Audio{Data: m4aOf(time.Second, 90*time.Second), MimeType: "audio/mp4"}, lim); !errors.Is(err, voice.ErrTooLong) {
		t.Fatalf("a 90-second M4A: %v; want voice.ErrTooLong", err)
	}
	if _, err := voice.Check(voice.Audio{Data: []byte("ftyp but nothing else"), MimeType: "audio/mp4"}, lim); !errors.Is(err, voice.ErrUnsupported) {
		t.Fatalf("an M4A with no header: %v; want voice.ErrUnsupported", err)
	}
}

// The length of a recording is read from the file, whatever its
// container: a browser's WebM (no Duration, clusters of unknown size) by
// its last block; an MP3 by its frames; Ogg and M4A as before. One whose
// length cannot be read is not measured.
func TestDuration(t *testing.T) {
	for _, s := range []int{2, 45, 61, 75} {
		d, ok := voice.Duration(voice.TestWebM(s, 10), "audio/webm")
		if !ok || d != time.Duration(s)*time.Second {
			t.Errorf("webm %ds: %v %v", s, d, ok)
		}
	}
	if d, ok := voice.Duration(voice.TestOgg(7, 0), "audio/ogg"); !ok || d != 7*time.Second {
		t.Errorf("ogg: %v %v", d, ok)
	}
	// MP3: 100 frames of MPEG 1 layer III at 128 kbit/s, 44.1 kHz (417 or
	// 418 bytes, 1152 samples each): 2.6 seconds.
	var mp3 []byte
	for range 100 {
		f := make([]byte, 417)
		f[0], f[1], f[2] = 0xFF, 0xFB, 0x90
		mp3 = append(mp3, f...)
	}
	if d, ok := voice.Duration(mp3, "audio/mpeg"); !ok || d < 2600*time.Millisecond || d > 2620*time.Millisecond {
		t.Errorf("mp3: %v %v", d, ok)
	}
	for _, x := range []struct {
		data []byte
		mime string
	}{{[]byte("not a recording"), "audio/webm"}, {[]byte{0x1A, 0x45, 0xDF, 0xA3, 0x80}, "audio/webm"}, {[]byte("xyz"), "audio/mpeg"}, {[]byte("abc"), "audio/wav"}} {
		if _, ok := voice.Duration(x.data, x.mime); ok {
			t.Errorf("%q measured", x.data)
		}
	}
}

// VF2 vf-length: the length a decoder plays, never a header's claim.
func TestLengthClaimsNotTrusted(t *testing.T) {
	lim := voice.Limits{MaxBytes: 4 << 20, MaxDuration: 60 * time.Second}
	box := func(typ string, payload []byte) []byte {
		out := binary.BigEndian.AppendUint32(nil, uint32(8+len(payload))) //nolint:gosec // test boxes are small
		return append(append(out, typ...), payload...)
	}
	// M4A: the headers say 5 seconds; the sample table holds 16 minutes.
	header := func(d time.Duration, n int) []byte {
		b := make([]byte, n)
		binary.BigEndian.PutUint32(b[12:16], 1000)
		binary.BigEndian.PutUint32(b[16:20], uint32(d/time.Millisecond)) //nolint:gosec // small
		return b
	}
	stts := binary.BigEndian.AppendUint32(make([]byte, 4), 1)
	stts = binary.BigEndian.AppendUint32(stts, 16*60*1000/20) // samples
	stts = binary.BigEndian.AppendUint32(stts, 20)            // 20 ms each
	mdia := box("mdia", append(box("mdhd", header(5*time.Second, 24)), box("minf", box("stbl", box("stts", stts)))...))
	moov := box("moov", append(box("mvhd", header(5*time.Second, 100)), box("trak", mdia)...))
	m4a := append(append(box("ftyp", []byte("M4A \x00\x00\x02\x00M4A isom")), moov...), box("mdat", make([]byte, 1<<10))...)
	if d, ok := voice.MP4Duration(m4a); !ok || d != 16*time.Minute {
		t.Errorf("M4A with a 5 s header over 16 minutes of samples: %v %v", d, ok)
	}
	if _, err := voice.Check(voice.Audio{Data: m4a, MimeType: "audio/mp4"}, lim); !errors.Is(err, voice.ErrTooLong) {
		t.Errorf("M4A of 16 minutes passed: %v", err)
	}
	// WebM: a second cluster starting again at 0 after 30 seconds.
	cluster := func(ms int) []byte {
		c := []byte{0x1F, 0x43, 0xB6, 0x75, 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
		c = append(c, 0xE7, 0x81, 0x00)                                    // Timecode 0
		return append(c, 0xA3, 0x85, 0x81, byte(ms>>8), byte(ms), 0x80, 0) //nolint:gosec // under 32768
	}
	webm := append(voice.TestWebM(30, 0), cluster(30_000)...)
	if d, ok := voice.WebMDuration(webm); ok {
		t.Errorf("WebM whose clusters start again at 0 read as %v", d)
	}
	if d, ok := voice.WebMDuration(voice.TestWebM(90, 0)); !ok || d != 90*time.Second {
		t.Errorf("a real 90 s WebM: %v %v", d, ok)
	}
	// Ogg: two links chained, each of 40 seconds, each from 0.
	second := voice.TestOgg(40, 0)
	for i := 0; i+18 <= len(second); i++ {
		if string(second[i:i+4]) == "OggS" {
			binary.LittleEndian.PutUint32(second[i+14:], 8) // its own serial
		}
	}
	if d, ok := voice.OggDuration(append(voice.TestOgg(40, 0), second...)); !ok || d < 80*time.Second-time.Second {
		t.Errorf("two chained Ogg links of 40 s: %v %v", d, ok)
	}
}

// Review of VF2 vf-length: what is played is counted from the audio
// itself, so times written to say little are not the length.
func TestLengthIsWhatIsPlayed(t *testing.T) {
	lim := voice.Limits{MaxBytes: 4 << 20, MaxDuration: 60 * time.Second}
	box := func(typ string, payload ...[]byte) []byte {
		var body []byte
		for _, p := range payload {
			body = append(body, p...)
		}
		out := binary.BigEndian.AppendUint32(nil, uint32(8+len(body))) //nolint:gosec // test boxes are small
		return append(append(out, typ...), body...)
	}
	u32 := func(v ...uint32) []byte {
		var b []byte
		for _, x := range v {
			b = binary.BigEndian.AppendUint32(b, x)
		}
		return b
	}
	// A fragmented M4A: headers of 5 s, no samples in the movie, 15
	// minutes of AAC frames in one fragment.
	mp4a := append(make([]byte, 24), u32(48000<<16)...)
	trak := box("trak",
		box("tkhd", u32(0, 0, 0, 1, 0)),
		box("mdia",
			box("mdhd", u32(0, 0, 0, 48000, 5*48000)),
			box("minf", box("stbl", box("stsd", u32(0, 1), box("mp4a", mp4a)), box("stts", u32(0, 0))))))
	moov := box("moov", box("mvhd", u32(0, 0, 0, 1000, 5000)), trak, box("mvex", box("trex", u32(0, 1, 1, 1024, 0, 0))))
	frames := uint32(15 * 60 * 48000 / 1024)
	frag := append(box("ftyp", []byte("M4A \x00\x00\x02\x00isom")), moov...)
	frag = append(frag, box("moof", box("traf", box("tfhd", u32(0, 1)), box("trun", u32(0, frames))))...)
	if d, ok := voice.MP4Duration(frag); !ok || d < 14*time.Minute {
		t.Errorf("a fragmented M4A of 15 minutes read as %v %v", d, ok)
	}
	if _, err := voice.Check(voice.Audio{Data: frag, MimeType: "audio/mp4"}, lim); !errors.Is(err, voice.ErrTooLong) {
		t.Errorf("a fragmented M4A of 15 minutes passed: %v", err)
	}
	// Its samples said to last one tick each: still an AAC frame each.
	tiny := append(append(box("ftyp", []byte("M4A \x00\x00\x02\x00isom")), moov...),
		box("moof", box("traf", box("tfhd", u32(0, 1)), box("trun", append(u32(0x100, 3000), make([]byte, 4*3000)...))))...)
	if d, _ := voice.MP4Duration(tiny); d < 60*time.Second {
		t.Errorf("3,000 AAC frames of one tick each read as %v", d)
	}

	// Ogg Opus: granules of 40 s over packets of 120 ms each, 80 s of them.
	ogg := voice.TestOgg(40, 0)
	page := func(granule uint64, packets int) []byte {
		h := make([]byte, 27)
		copy(h, "OggS")
		binary.LittleEndian.PutUint64(h[6:], granule)
		binary.LittleEndian.PutUint32(h[14:], 7)
		h[26] = byte(packets) //nolint:gosec // under 256
		for range packets {
			h = append(h, 2)
		}
		for range packets {
			h = append(h, 0xfb, 6) // CELT 20 ms, six frames: 120 ms
		}
		return h
	}
	for range 3 {
		ogg = append(ogg, page(40*48000+312, 250)...)
	}
	if d, ok := voice.OggDuration(ogg); !ok || d < 80*time.Second {
		t.Errorf("Ogg packets of 90 s under granules of 40 s read as %v %v", d, ok)
	}

	// WebM: one cluster, blocks a millisecond apart, each 120 ms of Opus.
	webm := voice.TestWebM(1, 0)
	cluster := []byte{0x1F, 0x43, 0xB6, 0x75, 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xE7, 0x82, 0x13, 0x88} // Timecode 5000
	for i := range 1000 {
		cluster = append(cluster, 0xA3, 0x86, 0x81, byte(i>>8), byte(i), 0x80, 0xfb, 6) //nolint:gosec // under 32768
	}
	if d, ok := voice.WebMDuration(append(webm, cluster...)); !ok || d < 120*time.Second {
		t.Errorf("WebM blocks of 120 ms a millisecond apart read as %v %v", d, ok)
	}
	// A second cluster at the same time, and a block that goes back: not
	// a recording taken.
	again := append(append(voice.TestWebM(1, 0), 0x1F, 0x43, 0xB6, 0x75, 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xE7, 0x81, 0x00), 0xA3, 0x85, 0x81, 0, 1, 0x80, 0)
	if d, ok := voice.WebMDuration(again); ok {
		t.Errorf("a cluster at the same time read as %v", d)
	}
	back := append(append([]byte{}, voice.TestWebM(2, 0)...), 0xA3, 0x85, 0x81, 0, 1, 0x80, 0)
	if d, ok := voice.WebMDuration(back); ok {
		t.Errorf("a block going back read as %v", d)
	}
	// Real recordings still pass.
	for _, s := range []int{3, 45} {
		if _, err := voice.Check(voice.Audio{Data: voice.TestWebM(s, 10), MimeType: "audio/webm"}, lim); err != nil {
			t.Errorf("a real %ds WebM: %v", s, err)
		}
		if _, err := voice.Check(voice.Audio{Data: voice.TestOgg(s, 10), MimeType: "audio/ogg"}, lim); err != nil {
			t.Errorf("a real %ds Ogg: %v", s, err)
		}
	}
}
