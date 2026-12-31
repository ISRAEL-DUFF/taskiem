// Package appcard draws a business app's card as a picture, for a chat app
// that shows pictures and buttons and not cards of its own (Telegram;
// docs/spec/business-apps.md §6.7). It draws what the Taskiem chat draws of
// the same facts, in the same colours: a company sends facts, and draws
// nothing itself. What it cannot draw whole it says it cannot, and the card
// is then sent in words.
package appcard

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/image/draw"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// Card is what is drawn.
type Card struct {
	// Name and Colour are the company's, as Taskiem checked them.
	Name, Colour string
	// Line is under the name: which of its commands this is.
	Line   string
	Answer *bizapps.Answer
	// Amount is a payment, large, and For what it is for; Pairs go under it.
	Amount, For string
	Pairs       []bizapps.Pair
	// Stamp is how it stands ("Paid"), its tone good, warn, bad or none.
	Stamp, Tone string
	// Photo is the answer's own picture.
	Photo image.Image
}

// ErrWords: the card is better said in words (nothing on it to draw, or a
// letter the fonts have no shape for).
var ErrWords = errors.New("appcard: this card is said in words")

// The sheet, in points. Rows past maxRows are said to be more, and read on
// the page.
const (
	wide    = 330.0
	pad     = 18.0
	inner   = wide - 2*pad
	maxRows = 6
)

func rgb(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255} //nolint:gosec // one byte of the three at a time
}

// The colours of web/src/kit.css (light): a picture is the same in both
// themes.
var (
	paper = rgb(0xfffefb)
	text  = rgb(0x111b21)
	muted = rgb(0x5c6b74)
	hair  = rgb(0xe4e8e6)
	good  = rgb(0x1a7f52)
	warn  = rgb(0xa8480b)
	bad   = rgb(0xb3261e)
	white = rgb(0xffffff)
	tiles = [4][2]color.RGBA{
		{rgb(0xd3f2e0), rgb(0x0e4a33)}, {rgb(0xf3e9da), rgb(0x453722)},
		{rgb(0xdbe8ff), rgb(0x1b3a72)}, {rgb(0xffe6bc), rgb(0x6a3f06)},
	}
	marks = map[string]color.RGBA{
		"green": rgb(0x1b7f3b), "teal": rgb(0x0f766e), "blue": rgb(0x1d5fd0), "purple": rgb(0x4535c8), "pink": rgb(0xb4246f),
		"red": rgb(0xb3261e), "orange": rgb(0xb4440e), "brown": rgb(0x6b4a35), "grey": rgb(0x4b5563),
	}
)

func toneInk(tone string) color.RGBA {
	switch tone {
	case "good":
		return good
	case "warn":
		return warn
	case "bad":
		return bad
	}
	return muted
}

// PNG is the card as a picture.
func (c Card) PNG() ([]byte, error) {
	if !c.draws() {
		return nil, ErrWords
	}
	size := &sheet{y: pad}
	size.card(c)
	if size.err != nil {
		return nil, size.err
	}
	if size.missing {
		return nil, ErrWords
	}
	dst := image.NewRGBA(image.Rect(0, 0, wide*scale, int((size.y+pad)*scale)))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(paper), image.Point{}, draw.Src)
	s := &sheet{paint: paint{dst: dst}, y: pad}
	if s.card(c); s.err != nil {
		return nil, s.err
	}
	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// draws: there is more on it than words.
func (c Card) draws() bool {
	if c.Photo != nil || c.Amount != "" || len(c.Pairs) > 0 {
		return true
	}
	a := c.Answer
	return a != nil && a.Type != bizapps.TypeText && (a.Type != bizapps.TypeList || len(a.Rows) > 0)
}

// sheet is a card being laid out, down to y.
type sheet struct {
	paint
	y float64
}

// para writes words over as many lines as they take.
func (s *sheet) para(f face, words string, x, w, high float64, ink color.RGBA) {
	for _, l := range s.wrap(f, words, w) {
		s.y += high
		s.words(f, l, x, s.y-high*.27, ink)
	}
}

func (s *sheet) card(c Card) {
	s.head(c)
	if c.Photo != nil {
		s.y += 12
		s.photo(c.Photo, pad, s.y, inner, inner*9/16, 14)
		s.y += inner * 9 / 16
	}
	if c.Amount != "" {
		s.title(c.Amount, nil)
		if c.For != "" {
			s.para(face{14.5, false}, c.For, pad, inner, 20, muted)
		}
	}
	if c.Answer != nil {
		s.answer(c.Answer)
	}
	if len(c.Pairs) > 0 {
		s.pairs(c.Pairs, false)
	}
}

func (s *sheet) head(c Card) {
	const r = 17.0
	ink, ok := marks[c.Colour]
	if !ok {
		ink = marks["green"]
	}
	top := s.y
	s.disc(pad+r, top+r, r, ink)
	name := plain(c.Name)
	for _, l := range name {
		f, first := face{16.5, true}, strings.ToUpper(string(l))
		s.words(f, first, pad+r-s.width(f, first)/2, top+r+6, white)
		break
	}
	x, stamp := pad+2*r+11, 0.0
	if c.Stamp != "" {
		stamp = s.stamp(c.Stamp, toneInk(c.Tone), top+r) + 10
	}
	f := face{16, true}
	lines := s.wrap(f, name, wide-pad-x-stamp-20)
	high := 21.0 * float64(len(lines))
	if c.Line != "" {
		high += 18
	}
	s.y = top + max(0, (2*r-high)/2)
	for i, l := range lines {
		s.y += 21
		s.words(f, l, x, s.y-6, text)
		if i == len(lines)-1 {
			s.shield(x+s.width(f, l)+5, s.y-18.5, 15, good, paper)
		}
	}
	if c.Line != "" {
		s.para(face{13.5, false}, c.Line, x, wide-pad-x-stamp, 18, muted)
	}
	s.y = max(s.y, top+2*r)
}

// stamp is a word in a frame at the right, its middle at y; how wide it is.
func (s *sheet) stamp(word string, ink color.RGBA, y float64) float64 {
	f := face{12.5, true}
	word = plain(word)
	w := s.width(f, word) + 18
	s.box(wide-pad-w, y-12, w, 24, 7, ink)
	s.box(wide-pad-w+1.3, y-10.7, w-2.6, 21.4, 5.8, paper)
	s.words(f, word, wide-pad-w+9, y+4.4, ink)
	return w
}

// title is an answer's first line, larger when it is a figure.
func (s *sheet) title(words string, st *bizapps.State) {
	f, high := face{19, true}, 26.0
	if figure(words) {
		f, high = face{27, true}, 34
	}
	s.y += 12
	w := 0.0
	if st != nil && st.Text != "" {
		w = s.stamp(st.Text, toneInk(st.Tone), s.y+high/2) + 10
	}
	s.para(s.fit(f, words, inner-w), words, pad, inner-w, high, text)
}

// fit is f, smaller where a word (a large figure) is wider than w: a figure
// is never cut in two.
func (s *sheet) fit(f face, words string, w float64) face {
	for _, word := range strings.Fields(plain(words)) {
		for f.size > 10 && s.width(f, word) > w {
			f.size -= .5
		}
	}
	return f
}

// figure: a short title that is mostly digits, as the chat's isFigure.
func figure(words string) bool {
	digits, letters := 0, 0
	for _, r := range words {
		switch {
		case unicode.IsDigit(r):
			digits++
		case unicode.IsLetter(r):
			letters++
		}
	}
	return digits > 0 && letters <= 2 && len([]rune(words)) <= 16
}

func (s *sheet) answer(a *bizapps.Answer) {
	home := a.Type == bizapps.TypeHome
	if !home && (a.Title != "" || a.State != nil) {
		s.title(a.Title, a.State)
	}
	if a.Sub != "" {
		if home {
			s.y += 8
		}
		s.para(face{14.5, false}, a.Sub, pad, inner, 20, muted)
	}
	if a.Text != "" {
		s.y += 6
		s.para(face{15, false}, a.Text, pad, inner, 21, text)
	}
	s.tiles(a.Tiles)
	s.people(a.People)
	if a.Progress != nil {
		s.y += 9
		s.para(face{14, false}, a.Progress.Value+" of "+a.Progress.Target, pad, inner, 20, muted)
		s.y += 6
		s.box(pad, s.y, inner, 7, 3.5, hair)
		if n := min(100, max(0, a.Progress.Percent)); n > 0 {
			s.box(pad, s.y, max(7, inner*float64(n)/100), 7, 3.5, good)
		}
		s.y += 7
	}
	if t := a.Terms; t != nil {
		s.pairs([]bizapps.Pair{t.Get, t.Give}, true)
		if len(a.Pairs) > 0 {
			s.y += 8
			s.box(pad, s.y, inner, 1, 0, hair)
		}
	}
	s.pairs(a.Pairs, false)
	s.rows(a.Rows)
	s.steps(a.Steps)
}

func (s *sheet) tiles(all []bizapps.Tile) {
	const gap, in = 8.0, 12.0
	w := (inner - gap) / 2
	label := face{13, false}
	for i := 0; i < len(all); i += 2 {
		row := all[i:min(i+2, len(all))]
		high := 0.0
		words, value := make([][2][]string, len(row)), face{17, true}
		tw := w
		if len(row) == 1 {
			tw = inner
		}
		for _, t := range row {
			value = s.fit(value, t.Value, tw-2*in)
		}
		for j, t := range row {
			l := t.Label
			if t.Sub != "" {
				l += " · " + t.Sub
			}
			words[j] = [2][]string{s.wrap(value, t.Value, tw-2*in), s.wrap(label, l, tw-2*in)}
			high = max(high, 2*in+22*float64(len(words[j][0]))+17*float64(len(words[j][1])))
		}
		s.y += gap
		if i == 0 {
			s.y += 6
		}
		for j := range row {
			ink := tiles[(i+j)%4]
			x, y := pad+float64(j)*(w+gap), s.y+in
			s.box(x, s.y, tw, high, 14, ink[0])
			for _, l := range words[j][0] {
				y += 22
				s.words(value, l, x+in, y-6, ink[1])
			}
			for _, l := range words[j][1] {
				y += 17
				s.words(label, l, x+in, y-4, ink[1])
			}
		}
		s.y += high
	}
}

// pairs are lines of a card: what it is at the left, how much at the right.
func (s *sheet) pairs(all []bizapps.Pair, big bool) {
	name, value, high := face{14.5, false}, face{14.5, true}, 20.0
	if big {
		name, value, high = face{16, false}, face{18, true}, 24
	}
	if len(all) > 0 {
		s.y += 6
	}
	for _, p := range all {
		s.y += 6
		value := s.fit(value, p.Value, inner*.6)
		vals := s.wrap(value, p.Value, inner*.6)
		w := 0.0
		for _, l := range vals {
			w = max(w, s.width(value, l))
		}
		top := s.y
		s.para(name, p.Label, pad, inner-w-14, high, muted)
		left := s.y
		s.y = top
		for _, l := range vals {
			s.y += high
			s.words(value, l, wide-pad-s.width(value, l), s.y-high*.27, text)
		}
		s.y = max(s.y, left)
	}
}

func (s *sheet) rows(all []bizapps.Row) {
	name, side, small := face{15, false}, face{15, true}, face{13, false}
	for i, r := range all[:min(len(all), maxRows)] {
		if s.y += 8; i > 0 {
			s.box(pad, s.y, inner, 1, 0, hair)
			s.y += 8
		}
		var vals, says []string
		w, ink := 0.0, muted
		if r.Value != "" {
			vals = s.wrap(side, r.Value, inner*.45)
		}
		if r.State != nil {
			says, ink = s.wrap(small, r.State.Text, inner*.45), toneInk(r.State.Tone)
		}
		for _, l := range vals {
			w = max(w, s.width(side, l))
		}
		for _, l := range says {
			w = max(w, s.width(small, l))
		}
		top := s.y
		s.para(name, r.Title, pad, inner-w-12, 20, text)
		if r.Sub != "" {
			s.para(small, r.Sub, pad, inner-w-12, 17, muted)
		}
		left := s.y
		s.y = top
		for _, l := range vals {
			s.y += 20
			s.words(side, l, wide-pad-s.width(side, l), s.y-5.4, text)
		}
		for _, l := range says {
			s.y += 17
			s.words(small, l, wide-pad-s.width(small, l), s.y-4, ink)
		}
		s.y = max(s.y, left)
	}
	if n := len(all) - maxRows; n > 0 {
		s.y += 8
		s.para(face{13.5, false}, "and "+strconv.Itoa(n)+" more", pad, inner, 19, muted)
	}
}

// step is one line with a mark before it.
func (s *sheet) step(mark func(y float64), title, sub string, strong bool) {
	s.y += 8
	top := s.y
	ink := text
	if !strong {
		ink = muted
	}
	s.para(face{15, strong}, title, pad+30, inner-30, 20, ink)
	if sub != "" {
		s.para(face{13, false}, sub, pad+30, inner-30, 17, muted)
	}
	mark(top + 10)
}

// ring is a circle's edge: what is still to come.
func (s *sheet) ring(y float64, ink color.RGBA) {
	s.disc(pad+9, y, 7.5, ink)
	s.disc(pad+9, y, 5.9, paper)
}

func (s *sheet) steps(all []bizapps.Step) {
	for _, x := range all {
		s.step(func(y float64) {
			switch x.State {
			case "done":
				s.disc(pad+9, y, 8.5, good)
				s.tick(pad+2.5, y-6.5, 13, white)
			case "now":
				s.ring(y, warn)
				s.disc(pad+9, y, 3.4, warn)
			default:
				s.ring(y, muted)
			}
		}, x.Title, x.Sub, x.State == "done" || x.State == "now")
	}
}

// people says who has done their part, a line each: a picture has no
// names to find by touch, so none is only a mark.
func (s *sheet) people(all []bizapps.Person) {
	for _, x := range all[:min(len(all), maxPeople)] {
		sub := x.Sub
		if sub == "" {
			sub = personWords[x.State]
		}
		if x.Turn {
			sub = strings.TrimSuffix("Their turn · "+sub, " · ")
		}
		s.step(func(y float64) {
			switch x.State {
			case "done":
				s.disc(pad+9, y, 8.5, good)
				s.tick(pad+2.5, y-6.5, 13, white)
			case "no", "late":
				s.ring(y, bad)
			case "waiting":
				s.ring(y, warn)
				s.disc(pad+9, y, 3.4, warn)
			default:
				s.ring(y, muted)
			}
		}, x.Name, sub, true)
	}
	if n := len(all) - maxPeople; n > 0 {
		s.y += 8
		s.para(face{13.5, false}, "and "+strconv.Itoa(n)+" more", pad, inner, 19, muted)
	}
}

const maxPeople = 12

var personWords = map[string]string{"done": "Done", "waiting": "Waiting", "late": "Late", "no": "Said no"}
