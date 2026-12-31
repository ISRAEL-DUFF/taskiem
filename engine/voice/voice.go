// Package voice turns voice notes into text (spec 11.6, decision 0029):
// one small interface in front of a speech-to-text service, a fake for
// tests, and implementations for the OpenAI-compatible transcription
// endpoint (OpenAI's own, or a self-hosted server speaking the same API),
// ElevenLabs' and Intron's, each built from its public API reference.
//
// Transcription is a beta, off unless an operator configures a provider
// (TASKIEM_TRANSCRIBE_*) and a tenant turns voice notes on. Audio is held
// in memory only, capped in size and duration before it leaves; the
// transcript is personal data, which the caller seals.
package voice

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Audio is a recording to transcribe.
type Audio struct {
	Data     []byte
	MimeType string // as the channel reported it ("audio/ogg; codecs=opus")
	// Language is a hint (ISO 639-1); "" lets the provider detect it.
	Language string
	// Prompt is the words the speech service is told to expect: the
	// business's product names and its staff's and riders' first names
	// (docs/spec/voice.md D16), never customers', and the banks most
	// paid.
	Prompt string
}

// Transcript is what was heard.
type Transcript struct {
	Text string
	// Language is what the provider reports it heard, when it says.
	Language string
	// Words are the words one by one with how sure the provider was of
	// each; none when it does not say.
	Words []Word
}

// Provider transcribes audio. Implementations must not keep the audio.
type Provider interface {
	Name() string
	Transcribe(ctx context.Context, a Audio) (Transcript, error)
}

// Hosted is a provider at one host, which the egress guard lets it reach.
type Hosted interface {
	Provider
	Host() string
}

// Errors a caller tells people apart.
var (
	ErrTooLarge    = errors.New("voice: the recording is too large")
	ErrTooLong     = errors.New("voice: the recording is too long")
	ErrUnsupported = errors.New("voice: not an audio format this takes")
	ErrEmpty       = errors.New("voice: no words were heard")
)

// Limits cap what is sent for transcription.
type Limits struct {
	MaxBytes    int64         // default 1 MiB
	MaxDuration time.Duration // default 60 seconds
}

// Defaults.
const (
	DefaultMaxBytes    = 1 << 20
	DefaultMaxDuration = 60 * time.Second
	DefaultRetention   = 7 * 24 * time.Hour
	// Ceilings an operator cannot raise past: WhatsApp's own audio limit
	// is 16 MB, and long recordings are not commands.
	maxBytesCeiling    = 16 << 20
	maxDurationCeiling = 5 * time.Minute
)

func (l Limits) withDefaults() Limits {
	if l.MaxBytes <= 0 {
		l.MaxBytes = DefaultMaxBytes
	}
	if l.MaxDuration <= 0 {
		l.MaxDuration = DefaultMaxDuration
	}
	return l
}

// WithDefaults is l with defaults filled in.
func (l Limits) WithDefaults() Limits { return l.withDefaults() }

// audioTypes are the containers taken (WhatsApp sends voice notes as
// Ogg/Opus; audio files may be any of these).
var audioTypes = map[string]string{
	"audio/ogg": "ogg", "audio/opus": "ogg", "audio/mpeg": "mp3", "audio/mp3": "mp3", "audio/mp4": "m4a",
	"audio/m4a": "m4a", "audio/x-m4a": "m4a", "audio/aac": "m4a", "audio/amr": "amr", "audio/wav": "wav", "audio/x-wav": "wav", "audio/webm": "webm",
}

// Extension is the file extension for a MIME type, or "" when the type is
// not taken.
func Extension(mime string) string {
	base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(mime)), ";")
	return audioTypes[strings.TrimSpace(base)]
}

// Check applies the limits to a recording before it is sent: the type, the
// size, and the duration read from the file itself, whatever its container
// (Duration: Ogg, M4A, WebM, MP3). A recording whose length cannot be read
// (WAV, AMR, or a file that is not what it says) is not taken: the speech
// service would hear and bill all of it, however long (VF2 vf-chat-voice).
func Check(a Audio, l Limits) (time.Duration, error) {
	l = l.withDefaults()
	if Extension(a.MimeType) == "" {
		return 0, ErrUnsupported
	}
	if int64(len(a.Data)) > l.MaxBytes {
		return 0, ErrTooLarge
	}
	if len(a.Data) == 0 {
		return 0, ErrEmpty
	}
	d, ok := Duration(a.Data, a.MimeType)
	if !ok {
		return 0, ErrUnsupported
	}
	if d > l.MaxDuration {
		return d, ErrTooLong
	}
	return d, nil
}

// MP4Duration reads an MP4/M4A file's length from its movie header
// (ISO/IEC 14496-12: moov › mvhd) and each track's media header (moov ›
// trak › mdia › mdhd): the longest of them, so a file whose movie header
// claims a second over a track of minutes is held to the track's length.
func MP4Duration(data []byte) (time.Duration, bool) {
	var longest time.Duration
	found := false
	var walk func(b []byte, depth int)
	walk = func(b []byte, depth int) {
		for len(b) >= 8 && depth < 6 {
			size := uint64(binary.BigEndian.Uint32(b[:4]))
			typ := string(b[4:8])
			head := uint64(8)
			switch size {
			case 1:
				if len(b) < 16 {
					return
				}
				size, head = binary.BigEndian.Uint64(b[8:16]), 16
			case 0:
				size = uint64(len(b))
			}
			if size < head || size > uint64(len(b)) {
				return
			}
			body := b[head:size]
			switch typ {
			case "trak":
				// What a decoder plays: the track's samples (stts), over
				// its media timescale. A header may claim seconds over a
				// sample table of minutes (VF2 vf-length).
				if d, ok := mp4TrackSamples(body); ok {
					found = true
					longest = max(longest, d)
				}
				walk(body, depth+1)
			case "moov", "mdia":
				walk(body, depth+1)
			case "mvhd", "mdhd":
				if d, ok := mp4HeaderDuration(body); ok {
					found = true
					longest = max(longest, d)
				}
			}
			b = b[size:]
		}
	}
	walk(data, 0)
	// What the samples play, fragments included (review of VF2).
	if d, ok := mp4Played(data); ok {
		found = true
		longest = max(longest, d)
	}
	return longest, found
}

// mp4Box is the body of the first box of typ directly inside b.
func mp4Box(b []byte, typ string) ([]byte, bool) {
	for len(b) >= 8 {
		size := uint64(binary.BigEndian.Uint32(b[:4]))
		head := uint64(8)
		switch size {
		case 1:
			if len(b) < 16 {
				return nil, false
			}
			size, head = binary.BigEndian.Uint64(b[8:16]), 16
		case 0:
			size = uint64(len(b))
		}
		if size < head || size > uint64(len(b)) {
			return nil, false
		}
		if string(b[4:8]) == typ {
			return b[head:size], true
		}
		b = b[size:]
	}
	return nil, false
}

// mp4TrackSamples is a track's length from its sample table: the sum of
// stts's sample counts times their durations (trak › mdia › minf › stbl ›
// stts), over the timescale of its media header (mdia › mdhd).
func mp4TrackSamples(trak []byte) (time.Duration, bool) {
	mdia, ok := mp4Box(trak, "mdia")
	if !ok {
		return 0, false
	}
	mdhd, ok := mp4Box(mdia, "mdhd")
	if !ok || len(mdhd) < 4 {
		return 0, false
	}
	var scale uint32
	switch mdhd[0] {
	case 0:
		if len(mdhd) < 16 {
			return 0, false
		}
		scale = binary.BigEndian.Uint32(mdhd[12:16])
	case 1:
		if len(mdhd) < 24 {
			return 0, false
		}
		scale = binary.BigEndian.Uint32(mdhd[20:24])
	}
	if scale == 0 {
		return 0, false
	}
	stts := mdia
	for _, t := range []string{"minf", "stbl", "stts"} {
		if stts, ok = mp4Box(stts, t); !ok {
			return 0, false
		}
	}
	if len(stts) < 8 {
		return 0, false
	}
	n := binary.BigEndian.Uint32(stts[4:8])
	var ticks uint64
	for i := uint64(0); i < uint64(n); i++ {
		at := 8 + i*8
		if at+8 > uint64(len(stts)) {
			break
		}
		ticks += uint64(binary.BigEndian.Uint32(stts[at:at+4])) * uint64(binary.BigEndian.Uint32(stts[at+4:at+8]))
		if ticks/uint64(scale) > uint64(24*time.Hour/time.Second) {
			return 24 * time.Hour, true
		}
	}
	return time.Duration(ticks/uint64(scale))*time.Second + time.Duration(ticks%uint64(scale))*time.Second/time.Duration(scale), true //nolint:gosec // bounded to a day above
}

// mp4HeaderDuration is an mvhd or mdhd box's duration over its timescale.
func mp4HeaderDuration(b []byte) (time.Duration, bool) {
	if len(b) < 4 {
		return 0, false
	}
	var scale uint32
	var dur uint64
	switch b[0] {
	case 0:
		if len(b) < 20 {
			return 0, false
		}
		scale, dur = binary.BigEndian.Uint32(b[12:16]), uint64(binary.BigEndian.Uint32(b[16:20]))
	case 1:
		if len(b) < 32 {
			return 0, false
		}
		scale, dur = binary.BigEndian.Uint32(b[20:24]), binary.BigEndian.Uint64(b[24:32])
	default:
		return 0, false
	}
	if scale == 0 || dur == 0xffffffff || dur == ^uint64(0) {
		return 0, false
	}
	secs := dur / uint64(scale)
	if secs > uint64(24*time.Hour/time.Second) {
		return 24 * time.Hour, true
	}
	frac := time.Duration(dur % uint64(scale)) //nolint:gosec // below scale, a uint32
	return time.Duration(secs)*time.Second + frac*time.Second/time.Duration(scale), true
}

// OggDuration reads an Ogg stream's length from its last page's granule
// position (RFC 3533 page header: "OggS", version, flags, a 64-bit
// little-endian granule position). Opus streams count 48 kHz samples
// (RFC 7845), less the pre-skip in the identification header.
func OggDuration(data []byte) (time.Duration, bool) {
	if len(data) < 27 || string(data[:4]) != "OggS" {
		return 0, false
	}
	// The largest granule position of any page, not the last page's: a
	// stream crafted to end on a page claiming one second, after pages of
	// minutes, would otherwise pass the duration cap while the provider
	// transcribes (and bills) all of it (security review R5). Every real
	// page starts with the capture pattern, so a pattern inside packet data
	// can only make the estimate longer, never shorter.
	// Each logical stream's own largest granule, added up: links chained
	// one after another (each with its own serial number) each count from
	// 0 again, and are all played (VF2 vf-length).
	streams := map[uint32]uint64{}
	found := false
	for i := 0; i+27 <= len(data); i++ {
		if data[i] != 'O' || string(data[i:i+4]) != "OggS" || data[i+4] != 0 {
			continue
		}
		g := binary.LittleEndian.Uint64(data[i+6 : i+14])
		if g == ^uint64(0) {
			continue // a page with no packet ending on it
		}
		serial := binary.LittleEndian.Uint32(data[i+14 : i+18])
		streams[serial], found = max(streams[serial], g), true
	}
	if !found {
		return 0, false
	}
	// Read page by page: what the Opus packets play, and granules that
	// only go forward within a stream (review of VF2). Pages that do not
	// follow one another are not a recording taken.
	played, ok := oggPlayed(data)
	if !ok {
		return 0, false
	}
	var granule uint64
	for _, g := range streams {
		if granule+g < granule {
			return 24 * time.Hour, true
		}
		granule += g
	}
	rate := uint64(48000)
	var preSkip uint64
	if i := strings.Index(string(data[:min(len(data), 512)]), "OpusHead"); i >= 0 && i+12 <= len(data) {
		preSkip = uint64(binary.LittleEndian.Uint16(data[i+10 : i+12]))
	} else if i := strings.Index(string(data[:min(len(data), 512)]), "\x01vorbis"); i >= 0 && i+16 <= len(data) {
		rate = uint64(binary.LittleEndian.Uint32(data[i+12 : i+16]))
		if rate < 1000 || rate > 192000 {
			return 0, false // not a sample rate audio uses: a rate this large would shrink the duration
		}
	}
	if granule < preSkip {
		granule = preSkip
	}
	n := granule - preSkip
	if n/rate > uint64(24*time.Hour/time.Second) {
		return 24 * time.Hour, true // absurd for a voice note: certainly too long
	}
	return max(played, time.Duration(n/rate)*time.Second+time.Duration(n%rate*uint64(time.Second)/rate)), true //nolint:gosec // bounded to a day above
}

// Config selects a provider (docs/languages.md#voice-notes).
type Config struct {
	// Provider: "openai" (the OpenAI-compatible transcription API),
	// "elevenlabs", "intron", "fake" (tests only), or "" for none: voice notes are answered with a
	// request to type.
	Provider string
	BaseURL  string
	APIKey   string
	Model    string
	Limits   Limits
	// Retention is how long a sealed transcript is kept.
	Retention time.Duration
}

// ConfigFromEnv reads TASKIEM_TRANSCRIBE_*.
func ConfigFromEnv(lookup func(string) (string, bool)) (Config, error) {
	get := func(k string) string { v, _ := lookup(k); return strings.TrimSpace(v) }
	c := Config{Provider: strings.ToLower(get("TASKIEM_TRANSCRIBE_PROVIDER")), BaseURL: get("TASKIEM_TRANSCRIBE_BASE_URL"),
		APIKey: get("TASKIEM_TRANSCRIBE_API_KEY"), Model: get("TASKIEM_TRANSCRIBE_MODEL"), Retention: DefaultRetention}
	switch c.Provider {
	case "", "off", "none":
		c.Provider = ""
		return c, nil
	case "openai":
		if c.APIKey == "" {
			return c, errors.New("TASKIEM_TRANSCRIBE_PROVIDER=openai needs TASKIEM_TRANSCRIBE_API_KEY")
		}
		if c.Model == "" {
			c.Model = OpenAIModelAt(c.BaseURL)
		}
	case "elevenlabs", "intron":
		if c.APIKey == "" {
			return c, fmt.Errorf("TASKIEM_TRANSCRIBE_PROVIDER=%s needs TASKIEM_TRANSCRIBE_API_KEY", c.Provider)
		}
		switch {
		case c.Provider == "intron" && c.Model != "":
			return c, errors.New("TASKIEM_TRANSCRIBE_MODEL: intron has no models to choose")
		case c.Provider == "elevenlabs" && c.Model == "":
			c.Model = DefaultElevenLabsModel
		}
	case "fake":
	default:
		return c, fmt.Errorf("TASKIEM_TRANSCRIBE_PROVIDER: unknown provider %q (openai, elevenlabs or intron)", c.Provider)
	}
	if s := get("TASKIEM_TRANSCRIBE_MAX_BYTES"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n < 1024 || n > maxBytesCeiling {
			return c, fmt.Errorf("TASKIEM_TRANSCRIBE_MAX_BYTES: %q is not between 1024 and %d", s, maxBytesCeiling)
		}
		c.Limits.MaxBytes = n
	}
	if s := get("TASKIEM_TRANSCRIBE_MAX_SECONDS"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || time.Duration(n)*time.Second > maxDurationCeiling {
			return c, fmt.Errorf("TASKIEM_TRANSCRIBE_MAX_SECONDS: %q is not between 1 and %d", s, int(maxDurationCeiling/time.Second))
		}
		c.Limits.MaxDuration = time.Duration(n) * time.Second
	}
	if s := get("TASKIEM_TRANSCRIBE_RETENTION"); s != "" {
		d, err := time.ParseDuration(s)
		if err != nil || d < time.Hour || d > 90*24*time.Hour {
			return c, fmt.Errorf("TASKIEM_TRANSCRIBE_RETENTION: %q is not a duration between 1h and 2160h", s)
		}
		c.Retention = d
	}
	c.Limits = c.Limits.withDefaults()
	return c, nil
}

// Fake is a provider for tests: it answers with Respond, or else Text, and
// records what it was sent.
type Fake struct {
	Respond func(a Audio) (Transcript, error)
	Text    string

	mu    sync.Mutex
	calls []Audio
}

func (f *Fake) Name() string { return "fake" }

func (f *Fake) Transcribe(ctx context.Context, a Audio) (Transcript, error) {
	if err := ctx.Err(); err != nil {
		return Transcript{}, err
	}
	f.mu.Lock()
	f.calls = append(f.calls, Audio{MimeType: a.MimeType, Language: a.Language, Data: append([]byte(nil), a.Data...)})
	f.mu.Unlock()
	if f.Respond != nil {
		return f.Respond(a)
	}
	return Transcript{Text: f.Text}, nil
}

// Calls returns what the fake was sent.
func (f *Fake) Calls() []Audio {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Audio(nil), f.calls...)
}

// New returns the provider c describes (nil when voice notes are off). A
// fake configured from the environment hears nothing; tests build their
// own.
func New(c Config, client HTTPClient) (Provider, error) {
	switch c.Provider {
	case "":
		return nil, nil
	case "openai":
		return &OpenAI{BaseURL: c.BaseURL, APIKey: c.APIKey, Model: c.Model, HTTP: client}, nil
	case "elevenlabs":
		return &ElevenLabs{BaseURL: c.BaseURL, APIKey: c.APIKey, Model: c.Model, HTTP: client}, nil
	case "intron":
		return &Intron{BaseURL: c.BaseURL, APIKey: c.APIKey, HTTP: client}, nil
	case "fake":
		return &Fake{}, nil
	}
	return nil, fmt.Errorf("voice: unknown provider %q", c.Provider)
}
