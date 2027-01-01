package appcard

import (
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
	"golang.org/x/text/unicode/norm"

	"github.com/israel-duff/taskiem/engine/pdf"
)

// paint draws on a sheet laid out in points, each scale dots of the
// picture. With no picture it only measures: a card is laid out once to
// know how tall it is, and again to be drawn.
type paint struct {
	dst   *image.RGBA
	faces map[face]font.Face
	// missing: a letter the fonts have no shape for.
	missing bool
	err     error
}

const scale = 3

type face struct {
	size float64
	bold bool
}

type fonts struct {
	regular, bold *sfnt.Font
	err           error
}

var loaded = sync.OnceValue(func() fonts {
	r, b := pdf.Faces()
	reg, err := opentype.Parse(r)
	if err != nil {
		return fonts{err: err}
	}
	bold, err := opentype.Parse(b)
	return fonts{regular: reg, bold: bold, err: err}
})

func (p *paint) font(f face) font.Face {
	if x := p.faces[f]; x != nil {
		return x
	}
	l := loaded()
	if l.err != nil {
		p.err = l.err
		return nil
	}
	from := l.regular
	if f.bold {
		from = l.bold
	}
	x, err := opentype.NewFace(from, &opentype.FaceOptions{Size: f.size * scale, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		p.err = err
		return nil
	}
	if p.faces == nil {
		p.faces = map[face]font.Face{}
	}
	p.faces[f] = x
	return x
}

// plain is words as they are drawn: signs that only decorate (an emoji)
// are left out, since the fonts have letters alone.
func plain(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\u200d' || r >= '\ufe00' && r <= '\ufe0f' || r >= 0x1f3fb && r <= 0x1f3ff:
			return -1
		case r != '✓' && unicode.In(r, unicode.So):
			return -1
		case unicode.IsSpace(r):
			return ' '
		}
		return r
	}, norm.NFC.String(s))
	return strings.Join(strings.Fields(s), " ")
}

func (p *paint) width(f face, s string) float64 {
	x := p.font(f)
	if x == nil {
		return 0
	}
	for _, r := range s {
		if _, ok := x.GlyphAdvance(r); !ok && r != ' ' {
			p.missing = true
		}
	}
	return float64(font.MeasureString(x, s)) / 64 / scale
}

// wrap is s in lines no wider than w: broken between words, and within one
// that is wider by itself.
func (p *paint) wrap(f face, s string, w float64) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(plain(s)) {
		if next := strings.TrimSpace(line + " " + word); p.width(f, next) <= w {
			line = next
			continue
		}
		if line != "" {
			out = append(out, line)
		}
		for line = word; p.width(f, line) > w; {
			rs, n := []rune(line), 1
			for n < len(rs)-1 && p.width(f, string(rs[:n+1])) <= w {
				n++
			}
			if n >= len(rs) {
				break
			}
			out, line = append(out, string(rs[:n])), string(rs[n:])
		}
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

// words writes one line with its left end at x and its letters standing on
// y.
func (p *paint) words(f face, s string, x, y float64, ink color.RGBA) {
	fc := p.font(f)
	if p.dst == nil || fc == nil {
		return
	}
	d := font.Drawer{Dst: p.dst, Src: image.NewUniform(ink), Face: fc, Dot: fixed.Point26_6{X: at(x), Y: at(y)}}
	d.DrawString(s)
}

func at(v float64) fixed.Int26_6 { return fixed.Int26_6(math.Round(v * scale * 64)) }

// fill paints a shape in one colour.
func (p *paint) fill(ink color.RGBA, shape func(z *vector.Rasterizer)) {
	if p.dst == nil {
		return
	}
	b := p.dst.Bounds()
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	shape(z)
	z.Draw(p.dst, b, image.NewUniform(ink), image.Point{})
}

func f32(v float64) float32 { return float32(v * scale) }

// round is a rectangle with round corners.
func round(z *vector.Rasterizer, x, y, w, h, r float64) {
	r = min(r, w/2, h/2)
	k := r * 0.5523
	z.MoveTo(f32(x+r), f32(y))
	z.LineTo(f32(x+w-r), f32(y))
	z.CubeTo(f32(x+w-r+k), f32(y), f32(x+w), f32(y+r-k), f32(x+w), f32(y+r))
	z.LineTo(f32(x+w), f32(y+h-r))
	z.CubeTo(f32(x+w), f32(y+h-r+k), f32(x+w-r+k), f32(y+h), f32(x+w-r), f32(y+h))
	z.LineTo(f32(x+r), f32(y+h))
	z.CubeTo(f32(x+r-k), f32(y+h), f32(x), f32(y+h-r+k), f32(x), f32(y+h-r))
	z.LineTo(f32(x), f32(y+r))
	z.CubeTo(f32(x), f32(y+r-k), f32(x+r-k), f32(y), f32(x+r), f32(y))
	z.ClosePath()
}

func (p *paint) box(x, y, w, h, r float64, ink color.RGBA) {
	p.fill(ink, func(z *vector.Rasterizer) { round(z, x, y, w, h, r) })
}

func (p *paint) disc(x, y, r float64, ink color.RGBA) { p.box(x-r, y-r, 2*r, 2*r, r, ink) }

// line is a stroke of width w through pts, its ends round.
func (p *paint) line(ink color.RGBA, w float64, pts ...[2]float64) {
	var a [2]float64
	for i, b := range pts {
		p.disc(b[0], b[1], w/2, ink)
		from := a
		a = b
		if i == 0 {
			continue
		}
		dx, dy := b[0]-from[0], b[1]-from[1]
		n := math.Hypot(dx, dy)
		if n == 0 {
			continue
		}
		ox, oy := -dy/n*w/2, dx/n*w/2
		p.fill(ink, func(z *vector.Rasterizer) {
			z.MoveTo(f32(from[0]+ox), f32(from[1]+oy))
			z.LineTo(f32(b[0]+ox), f32(b[1]+oy))
			z.LineTo(f32(b[0]-ox), f32(b[1]-oy))
			z.LineTo(f32(from[0]-ox), f32(from[1]-oy))
			z.ClosePath()
		})
	}
}

// tick is a check mark in a square of size s with its corner at x, y.
func (p *paint) tick(x, y, s float64, ink color.RGBA) {
	p.line(ink, s*.13, [2]float64{x + s*.2, y + s*.53}, [2]float64{x + s*.42, y + s*.74}, [2]float64{x + s*.8, y + s*.28})
}

// shield is the mark of a company Taskiem checked.
func (p *paint) shield(x, y, s float64, ink, on color.RGBA) {
	u := func(v float64) float32 { return f32(v * s / 24) }
	ox, oy := f32(x), f32(y)
	p.fill(ink, func(z *vector.Rasterizer) {
		z.MoveTo(ox+u(12), oy+u(2))
		z.LineTo(ox+u(20), oy+u(5.4))
		z.LineTo(ox+u(20), oy+u(11))
		z.CubeTo(ox+u(20), oy+u(16.5), ox+u(16.2), oy+u(20.4), ox+u(12), oy+u(22))
		z.CubeTo(ox+u(7.8), oy+u(20.4), ox+u(4), oy+u(16.5), ox+u(4), oy+u(11))
		z.LineTo(ox+u(4), oy+u(5.4))
		z.ClosePath()
	})
	k := s / 24
	p.line(on, 2.4*k, [2]float64{x + 8.4*k, y + 12*k}, [2]float64{x + 11*k, y + 14.6*k}, [2]float64{x + 15.8*k, y + 9.4*k})
}

// photo fills a box with a picture, cut to its shape, its corners round.
func (p *paint) photo(img image.Image, x, y, w, h, r float64) {
	if p.dst == nil {
		return
	}
	box := image.Rect(int(x*scale), int(y*scale), int((x+w)*scale), int((y+h)*scale))
	from := img.Bounds()
	if want := w / h; float64(from.Dx())/float64(from.Dy()) > want {
		cut := (from.Dx() - int(float64(from.Dy())*want)) / 2
		from.Min.X, from.Max.X = from.Min.X+cut, from.Max.X-cut
	} else {
		cut := (from.Dy() - int(float64(from.Dx())/want)) / 2
		from.Min.Y, from.Max.Y = from.Min.Y+cut, from.Max.Y-cut
	}
	sized := image.NewRGBA(box)
	draw.CatmullRom.Scale(sized, box, img, from, draw.Src, nil)
	b := p.dst.Bounds()
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	round(z, x, y, w, h, r)
	z.Draw(p.dst, b, sized, image.Point{})
}
