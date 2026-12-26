package voice

import (
	"encoding/binary"
	"math"
	"time"
)

// Duration measures a recording's length from the file itself, whatever
// its container: Ogg (OggDuration), M4A/MP4 (MP4Duration), WebM
// (WebMDuration) and MP3 (MP3Duration). ok is false when the length
// cannot be read: such a recording is not taken (docs/spec/voice.md
// §20), as a length said by the sender is only a hint.
func Duration(data []byte, mime string) (time.Duration, bool) {
	switch Extension(mime) {
	case "ogg":
		return OggDuration(data)
	case "m4a":
		return MP4Duration(data)
	case "webm":
		return WebMDuration(data)
	case "mp3":
		return MP3Duration(data)
	}
	return 0, false
}

// WebM (Matroska) element ids read for the length.
const (
	webmEBML          = 0x1A45DFA3
	webmSegment       = 0x18538067
	webmInfo          = 0x1549A966
	webmTimecodeScale = 0x2AD7B1
	webmDuration      = 0x4489
	webmCluster       = 0x1F43B675
	webmTimecode      = 0xE7
	webmSimpleBlock   = 0xA3
	webmBlockGroup    = 0xA0
	webmBlock         = 0xA1
	webmTracks        = 0x1654AE6B
	webmTrackEntry    = 0xAE
	webmCodecID       = 0x86
)

// WebMDuration reads a WebM file's length: the Segment's Info Duration
// when it has one, and the last block's time (its Cluster's Timecode and
// the block's own) when that is later. A browser's recorder (MediaRecorder)
// writes no Duration and clusters of unknown size, so the blocks are what
// say how long it is. The longest of these is taken, so a file whose
// Duration claims a second over clusters of minutes is held to the
// clusters'.
func WebMDuration(data []byte) (time.Duration, bool) {
	scale := uint64(1_000_000) // nanoseconds a tick, Matroska's default
	var infoTicks float64
	var cluster, last uint64
	clusters := 0
	found := false
	// What the blocks' Opus packets play (review of VF2): times can say
	// little while each block carries far more.
	var played uint64
	prev := int64(-1)
	for off := 0; off < len(data); {
		id, n := webmID(data[off:])
		if n == 0 {
			break
		}
		size, m, unknown := webmVint(data[off+n:])
		if m == 0 {
			break
		}
		at := off + n + m
		switch id {
		case webmSegment, webmCluster, webmInfo, webmBlockGroup, webmTracks, webmTrackEntry:
			// Read inside: their children follow at once.
			off = at
			continue
		}
		if unknown || size > uint64(len(data)-at) { //nolint:gosec // at <= len(data)
			break
		}
		body := data[at : at+int(size)] //nolint:gosec // size <= len(data)-at, checked above
		switch id {
		case webmEBML:
		case webmTimecodeScale:
			if v := webmUint(body); v > 0 {
				scale = v
			}
		case webmDuration:
			switch len(body) {
			case 4:
				infoTicks = float64(math.Float32frombits(binary.BigEndian.Uint32(body)))
			case 8:
				infoTicks = math.Float64frombits(binary.BigEndian.Uint64(body))
			}
			if infoTicks > 0 && !math.IsInf(infoTicks, 0) && !math.IsNaN(infoTicks) {
				found = true
			} else {
				infoTicks = 0
			}
		case webmTimecode:
			// Clusters' times only go forward: one that starts before a block
			// already read would hide the clusters before it from the length
			// (VF2 vf-length), so the length is not known and the file is
			// not taken.
			t := webmUint(body)
			if clusters > 0 && (t <= cluster || t < last) {
				return 0, false
			}
			cluster = t
			clusters++
		case webmCodecID:
			// A browser records Opus; another codec's packets cannot be
			// counted here.
			if string(body) != "A_OPUS" {
				return 0, false
			}
		case webmSimpleBlock, webmBlock:
			// The track's number, then the block's time from its cluster's
			// (a signed 16-bit count of ticks); blocks never go back.
			if _, k, _ := webmVint(body); k > 0 && len(body) >= k+2 {
				rel := int64(int16(binary.BigEndian.Uint16(body[k : k+2]))) //nolint:gosec // the two bytes as signed, as Matroska writes them
				t := int64(cluster) + rel                                   //nolint:gosec // a tick count, far under int64's range for any real file
				if t < prev {
					return 0, false
				}
				prev = t
				if t > 0 {
					last = max(last, uint64(t))
				}
				found = true
				if id == webmSimpleBlock {
					n, ok := webmBlockPlayed(body)
					if !ok {
						return 0, false
					}
					played += n
				}
			}
		}
		off = at + int(size) //nolint:gosec // as above
	}
	if !found {
		return 0, false
	}
	ticks := max(float64(last), infoTicks)
	ns := ticks * float64(scale)
	if ns > float64(24*time.Hour) {
		return 24 * time.Hour, true // absurd for a voice note: certainly too long
	}
	return max(time.Duration(ns), samplesTime(played, 48000)), true
}

// webmID reads an element id (its bytes as a number, marker kept).
func webmID(b []byte) (uint32, int) {
	if len(b) == 0 || b[0] == 0 {
		return 0, 0
	}
	n := 1
	for mask := byte(0x80); b[0]&mask == 0; mask >>= 1 {
		n++
	}
	if n > 4 || len(b) < n {
		return 0, 0
	}
	var id uint32
	for i := range n {
		id = id<<8 | uint32(b[i])
	}
	return id, n
}

// webmVint reads a size: its value, its length, and whether it is the
// reserved "unknown" size.
func webmVint(b []byte) (uint64, int, bool) {
	if len(b) == 0 || b[0] == 0 {
		return 0, 0, false
	}
	n := 1
	for mask := byte(0x80); b[0]&mask == 0; mask >>= 1 {
		n++
	}
	if len(b) < n {
		return 0, 0, false
	}
	v := uint64(b[0] & (0xFF >> n))
	all := v == uint64(0xFF>>n)
	for i := 1; i < n; i++ {
		v = v<<8 | uint64(b[i])
		all = all && b[i] == 0xFF
	}
	return v, n, all
}

func webmUint(b []byte) uint64 {
	if len(b) > 8 {
		return 0
	}
	var v uint64
	for _, c := range b {
		v = v<<8 | uint64(c)
	}
	return v
}

// MP3Duration adds up an MP3's frames (each says its own bit rate and
// sample rate, so a file of varying rate is measured as it is), after an
// ID3v2 tag. ok is false when no frame is found.
func MP3Duration(data []byte) (time.Duration, bool) {
	b := data
	if len(b) >= 10 && string(b[:3]) == "ID3" {
		size := 0
		for _, c := range b[6:10] {
			size = size<<7 | int(c&0x7F)
		}
		n := 10 + size
		if b[5]&0x10 != 0 {
			n += 10
		}
		if n > len(b) {
			return 0, false
		}
		b = b[n:]
	}
	var total time.Duration
	frames := 0
	for off := 0; off+4 <= len(b); {
		n, samples, rate := mp3Frame(b[off:])
		if n == 0 {
			// Not a frame here (a tag at the end, a stray byte): look on.
			off++
			continue
		}
		total += time.Duration(samples) * time.Second / time.Duration(rate)
		frames++
		off += n
	}
	if frames == 0 {
		return 0, false
	}
	return total, true
}

// mp3Frame is the MPEG audio frame starting at b: its length, how many
// samples it holds and at what rate; 0 when b starts no frame.
func mp3Frame(b []byte) (int, int, int) {
	if len(b) < 4 || b[0] != 0xFF || b[1]&0xE0 != 0xE0 {
		return 0, 0, 0
	}
	version := (b[1] >> 3) & 3 // 0: 2.5, 1: reserved, 2: 2, 3: 1
	layer := (b[1] >> 1) & 3   // 0: reserved, 1: III, 2: II, 3: I
	bitrateIdx := b[2] >> 4
	rateIdx := (b[2] >> 2) & 3
	padding := int((b[2] >> 1) & 1)
	if version == 1 || layer == 0 || bitrateIdx == 0 || bitrateIdx == 15 || rateIdx == 3 {
		return 0, 0, 0
	}
	rates := [4][3]int{{11025, 12000, 8000}, {}, {22050, 24000, 16000}, {44100, 48000, 32000}}
	rate := rates[version][rateIdx]
	var bitrate int
	switch {
	case version == 3 && layer == 3:
		bitrate = []int{0, 32, 64, 96, 128, 160, 192, 224, 256, 288, 320, 352, 384, 416, 448}[bitrateIdx]
	case version == 3 && layer == 2:
		bitrate = []int{0, 32, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 384}[bitrateIdx]
	case version == 3:
		bitrate = []int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[bitrateIdx]
	case layer == 3:
		bitrate = []int{0, 32, 48, 56, 64, 80, 96, 112, 128, 144, 160, 176, 192, 224, 256}[bitrateIdx]
	default:
		bitrate = []int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[bitrateIdx]
	}
	bitrate *= 1000
	switch {
	case layer == 3: // layer I
		return (12*bitrate/rate + padding) * 4, 384, rate
	case layer == 2 || version == 3: // layer II, or MPEG 1 layer III
		return 144*bitrate/rate + padding, 1152, rate
	default: // MPEG 2 and 2.5 layer III
		return 72*bitrate/rate + padding, 576, rate
	}
}

// TestWebM builds a WebM voice note of the given length for tests, as a
// browser's recorder writes one: an EBML header (DocType webm), a Segment
// of unknown size with one audio track and no Duration, and one Cluster
// of unknown size whose last block is at the end; pad bytes of filler in
// the first block let its size grow.
func TestWebM(seconds, pad int) []byte {
	el := func(id []byte, body []byte) []byte {
		out := append([]byte{}, id...)
		n := len(body)
		out = append(out, 0x01, 0, 0, 0, 0, 0, 0, 0) // an 8-byte size
		for i := range 7 {
			out[len(out)-1-i] = byte(n >> (8 * i)) //nolint:gosec // the byte wanted
		}
		return append(out, body...)
	}
	unknown := func(id []byte) []byte {
		return append(append([]byte{}, id...), 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF)
	}
	head := el([]byte{0x1A, 0x45, 0xDF, 0xA3}, el([]byte{0x42, 0x82}, []byte("webm")))
	track := el([]byte{0xAE}, append(el([]byte{0xD7}, []byte{1}), el([]byte{0x83}, []byte{2})...))
	tracks := el([]byte{0x16, 0x54, 0xAE, 0x6B}, track)
	info := el([]byte{0x15, 0x49, 0xA9, 0x66}, el([]byte{0x2A, 0xD7, 0xB1}, []byte{0x0F, 0x42, 0x40}))
	ms := seconds * 1000
	// A cluster's blocks are within 32 seconds of its time: one cluster
	// each 30 seconds.
	var clusters []byte
	for start := 0; ; start += 30_000 {
		c := unknown([]byte{0x1F, 0x43, 0xB6, 0x75})
		c = append(c, el([]byte{0xE7}, binary.BigEndian.AppendUint32(nil, uint32(start)))...) //nolint:gosec // test lengths are small
		first := append([]byte{0x81, 0, 0, 0x80}, make([]byte, pad)...)
		if start > 0 {
			first = []byte{0x81, 0, 0, 0x80}
		}
		c = append(c, el([]byte{0xA3}, first)...)
		end := min(ms-start, 30_000)
		c = append(c, el([]byte{0xA3}, []byte{0x81, byte(end >> 8), byte(end), 0x80, 0})...) //nolint:gosec // under 32768
		clusters = append(clusters, c...)
		if start+30_000 >= ms {
			break
		}
	}
	seg := unknown([]byte{0x18, 0x53, 0x80, 0x67})
	seg = append(seg, info...)
	seg = append(seg, tracks...)
	seg = append(seg, clusters...)
	return append(head, seg...)
}
