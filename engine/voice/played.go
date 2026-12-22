package voice

import (
	"encoding/binary"
	"time"
)

// What a decoder plays, counted from the audio itself rather than the
// container's times (review of VF2 vf-length): a container's times can be
// written to say little while each packet or sample carries far more
// sound, and the speech service is paid for the sound. Each length here
// is a floor; the measure taken is the longest of it and the container's.

// maxDay bounds every count: absurd for a voice note, certainly too long.
const maxDay = 24 * time.Hour

// opusSamples is how many 48 kHz samples one Opus packet plays, from its
// table-of-contents byte (RFC 6716 §3.1): its frames' size times their
// count. 0 for an empty or broken packet.
func opusSamples(p []byte) uint64 {
	if len(p) == 0 {
		return 0
	}
	toc := p[0]
	config := toc >> 3
	var frame uint64 // in 48 kHz samples
	switch {
	case config < 12: // SILK: 10, 20, 40, 60 ms
		frame = [4]uint64{480, 960, 1920, 2880}[config%4]
	case config < 16: // Hybrid: 10, 20 ms
		frame = [2]uint64{480, 960}[config%2]
	default: // CELT: 2.5, 5, 10, 20 ms
		frame = [4]uint64{120, 240, 480, 960}[config%4]
	}
	var frames uint64
	switch toc & 3 {
	case 0:
		frames = 1
	case 1, 2:
		frames = 2
	default:
		if len(p) < 2 {
			return 0
		}
		frames = uint64(p[1] & 0x3f)
	}
	// A packet plays 120 ms at most.
	return min(frame*frames, 5760)
}

// samplesTime is n samples at rate a second.
func samplesTime(n, rate uint64) time.Duration {
	if rate == 0 {
		return 0
	}
	if n/rate > uint64(maxDay/time.Second) {
		return maxDay
	}
	return time.Duration(n/rate)*time.Second + time.Duration(n%rate*uint64(time.Second)/rate) //nolint:gosec // bounded to a day above
}

// oggPlayed walks an Ogg file page by page (RFC 3533) and adds up what
// each Opus stream's packets play, its two header packets left out; a
// Vorbis stream (whose packets' lengths need its setup header) is held
// to granules that only go forward. ok is false when the pages are not
// one after another, a granule goes back within a stream, or a stream's
// codec is neither.
func oggPlayed(data []byte) (time.Duration, bool) {
	type stream struct {
		opus, vorbis bool
		packets      int
		played       uint64
		granule      uint64
		partial      []byte
	}
	streams := map[uint32]*stream{}
	var total uint64
	for off := 0; off < len(data); {
		if off+27 > len(data) || string(data[off:off+4]) != "OggS" || data[off+4] != 0 {
			return 0, false
		}
		g := binary.LittleEndian.Uint64(data[off+6 : off+14])
		serial := binary.LittleEndian.Uint32(data[off+14 : off+18])
		nseg := int(data[off+26])
		if off+27+nseg > len(data) {
			return 0, false
		}
		table := data[off+27 : off+27+nseg]
		at := off + 27 + nseg
		st := streams[serial]
		if st == nil {
			st = &stream{}
			streams[serial] = st
		}
		if g != ^uint64(0) {
			if g < st.granule {
				return 0, false
			}
			st.granule = g
		}
		for _, n := range table {
			if at+int(n) > len(data) {
				return 0, false
			}
			st.partial = append(st.partial, data[at:at+int(n)]...)
			at += int(n)
			if n == 255 {
				continue
			}
			p := st.partial
			st.partial = nil
			st.packets++
			switch {
			case st.packets == 1:
				st.opus = len(p) >= 8 && string(p[:8]) == "OpusHead"
				st.vorbis = len(p) >= 7 && string(p[1:7]) == "vorbis"
				if !st.opus && !st.vorbis {
					return 0, false
				}
			case st.opus && st.packets > 2:
				st.played += opusSamples(p)
				total += opusSamples(p)
				if total/48000 > uint64(maxDay/time.Second) {
					return maxDay, true
				}
			}
		}
		off = at
	}
	if len(streams) == 0 {
		return 0, false
	}
	return samplesTime(total, 48000), true
}

// webmBlockPlayed is what one WebM block's Opus packet plays, in 48 kHz
// samples: the block's track number, its time, its flags, then the
// packet. A block whose frames are laced (several in one) is not one a
// recorder writes: ok false.
func webmBlockPlayed(body []byte) (uint64, bool) {
	_, k, _ := webmVint(body)
	if k == 0 || len(body) < k+3 {
		return 0, false
	}
	if body[k+2]&0x06 != 0 {
		return 0, false
	}
	return opusSamples(body[k+3:]), true
}

// mp4Track is what is known of one MP4 track for what it plays.
type mp4Track struct {
	scale uint64
	// floor is the least a sample plays, in the track's ticks: an AAC
	// frame (1024 samples at its sample rate), an Opus frame's 2.5 ms.
	floor uint64
	// defDur is the fragments' default sample duration (mvex › trex).
	defDur uint64
	ticks  uint64
}

// mp4Played adds up what each track's samples play: the sample table
// (stts) and every fragment's runs (moof › traf › trun), each sample at
// least its codec's smallest frame. A track whose codec is neither AAC
// (mp4a) nor Opus is not measured here. ok is false when no track is.
func mp4Played(data []byte) (time.Duration, bool) {
	tracks := map[uint32]*mp4Track{}
	boxes := func(b []byte, f func(typ string, body []byte)) {
		for len(b) >= 8 {
			size := uint64(binary.BigEndian.Uint32(b[:4]))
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
			f(string(b[4:8]), b[head:size])
			b = b[size:]
		}
	}
	add := func(tr *mp4Track, ticks uint64) {
		if tr.ticks+ticks < tr.ticks {
			tr.ticks = ^uint64(0)
			return
		}
		tr.ticks += ticks
	}
	// A sample's ticks, at least the codec's frame.
	at := func(tr *mp4Track, count, dur uint64) uint64 {
		d := max(dur, tr.floor)
		if count > 0 && d > ^uint64(0)/count {
			return ^uint64(0)
		}
		return count * d
	}
	boxes(data, func(typ string, body []byte) {
		switch typ {
		case "moov":
			boxes(body, func(typ string, body []byte) {
				switch typ {
				case "trak":
					id, tr, ok := mp4TrackOf(body)
					if !ok {
						return
					}
					tracks[id] = tr
					if stts, ok := mp4Path(body, "mdia", "minf", "stbl", "stts"); ok && len(stts) >= 8 {
						n := binary.BigEndian.Uint32(stts[4:8])
						for i := uint64(0); i < uint64(n) && 8+i*8+8 <= uint64(len(stts)); i++ {
							e := stts[8+i*8:]
							add(tr, at(tr, uint64(binary.BigEndian.Uint32(e[:4])), uint64(binary.BigEndian.Uint32(e[4:8]))))
						}
					}
				case "mvex":
					boxes(body, func(typ string, body []byte) {
						if typ == "trex" && len(body) >= 16 {
							if tr := tracks[binary.BigEndian.Uint32(body[4:8])]; tr != nil {
								tr.defDur = uint64(binary.BigEndian.Uint32(body[12:16]))
							}
						}
					})
				}
			})
		case "moof":
			boxes(body, func(typ string, body []byte) {
				if typ != "traf" {
					return
				}
				var tr *mp4Track
				def := uint64(0)
				boxes(body, func(typ string, body []byte) {
					switch typ {
					case "tfhd":
						if len(body) < 8 {
							return
						}
						flags := uint32(body[1])<<16 | uint32(body[2])<<8 | uint32(body[3])
						tr = tracks[binary.BigEndian.Uint32(body[4:8])]
						if tr == nil {
							return
						}
						def = tr.defDur
						o := 8
						if flags&0x01 != 0 {
							o += 8
						}
						if flags&0x02 != 0 {
							o += 4
						}
						if flags&0x08 != 0 && o+4 <= len(body) {
							def = uint64(binary.BigEndian.Uint32(body[o : o+4]))
						}
					case "trun":
						if tr == nil || len(body) < 8 {
							return
						}
						flags := uint32(body[1])<<16 | uint32(body[2])<<8 | uint32(body[3])
						n := uint64(binary.BigEndian.Uint32(body[4:8]))
						o := 8
						if flags&0x01 != 0 {
							o += 4
						}
						if flags&0x04 != 0 {
							o += 4
						}
						if flags&0x100 == 0 {
							add(tr, at(tr, n, def))
							return
						}
						each := 4
						for _, f := range []uint32{0x200, 0x400, 0x800} {
							if flags&f != 0 {
								each += 4
							}
						}
						for i := uint64(0); i < n; i++ {
							if o+4 > len(body) {
								// Samples said but not described: each its
								// codec's frame.
								add(tr, at(tr, n-i, 0))
								return
							}
							add(tr, at(tr, 1, uint64(binary.BigEndian.Uint32(body[o:o+4]))))
							o += each
						}
					}
				})
			})
		}
	})
	var longest time.Duration
	found := false
	for _, tr := range tracks {
		found = true
		longest = max(longest, samplesTime(tr.ticks, tr.scale))
	}
	return longest, found
}

// mp4Path is the body of the box at the path inside b.
func mp4Path(b []byte, path ...string) ([]byte, bool) {
	for _, typ := range path {
		var ok bool
		if b, ok = mp4Box(b, typ); !ok {
			return nil, false
		}
	}
	return b, true
}

// mp4TrackOf reads a track's id (tkhd), timescale (mdhd) and the least
// one of its samples plays (stsd: AAC's 1024 samples at its sample rate,
// Opus's 2.5 ms). ok is false for a track of another codec.
func mp4TrackOf(trak []byte) (uint32, *mp4Track, bool) {
	tkhd, ok := mp4Box(trak, "tkhd")
	if !ok || len(tkhd) < 4 {
		return 0, nil, false
	}
	var id uint32
	switch {
	case tkhd[0] == 0 && len(tkhd) >= 16:
		id = binary.BigEndian.Uint32(tkhd[12:16])
	case tkhd[0] == 1 && len(tkhd) >= 24:
		id = binary.BigEndian.Uint32(tkhd[20:24])
	default:
		return 0, nil, false
	}
	mdhd, ok := mp4Path(trak, "mdia", "mdhd")
	if !ok || len(mdhd) < 4 {
		return 0, nil, false
	}
	var scale uint64
	switch {
	case mdhd[0] == 0 && len(mdhd) >= 16:
		scale = uint64(binary.BigEndian.Uint32(mdhd[12:16]))
	case mdhd[0] == 1 && len(mdhd) >= 24:
		scale = uint64(binary.BigEndian.Uint32(mdhd[20:24]))
	}
	if scale == 0 {
		return 0, nil, false
	}
	stsd, ok := mp4Path(trak, "mdia", "minf", "stbl", "stsd")
	if !ok || len(stsd) < 16 {
		return 0, nil, false
	}
	entry := stsd[8:]
	codec := string(entry[4:8])
	tr := &mp4Track{scale: scale}
	switch codec {
	case "mp4a":
		// AudioSampleEntry: the sample rate, 16.16, 24 bytes into it.
		rate := uint64(0)
		if len(entry) >= 8+28 {
			rate = uint64(binary.BigEndian.Uint32(entry[8+24:8+28]) >> 16)
		}
		if rate == 0 {
			rate = 8000 // the least AAC is written at: the longest a frame is
		}
		tr.floor = (1024*scale + rate - 1) / rate
	case "Opus":
		tr.floor = (scale + 399) / 400 // 2.5 ms
	default:
		return 0, nil, false
	}
	return id, tr, true
}
