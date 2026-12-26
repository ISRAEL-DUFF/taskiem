package pdf

import (
	"fmt"
	"image"
)

// An image drawn on a page: its pixels as 8-bit RGB, and an alpha mask
// when any pixel is not opaque, each written once however often it is
// drawn.
type pdfImage struct {
	w, h     int
	rgb      []byte
	alpha    []byte
	id, mask int
	src      image.Image
}

// Image draws img into the box at x, y (its top-left corner), w by h
// points, keeping its shape: it is scaled to fit and centred in the box.
// Drawing the same img again reuses it.
func (d *Doc) Image(img image.Image, x, y, w, h float64) {
	if img == nil {
		return
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return
	}
	idx := -1
	for i, im := range d.images {
		if im.src == img {
			idx = i
		}
	}
	if idx < 0 {
		d.images = append(d.images, newImage(img))
		idx = len(d.images) - 1
	}
	im := d.images[idx]
	scale := min(w/float64(im.w), h/float64(im.h))
	dw, dh := float64(im.w)*scale, float64(im.h)*scale
	left, top := x+(w-dw)/2, y+(h-dh)/2
	fmt.Fprintf(d.cur, "q %s 0 0 %s %s %s cm /Im%d Do Q\n", num(dw), num(dh), num(left), num(d.PageHeight-top-dh), idx+1)
}

func newImage(img image.Image) *pdfImage {
	b := img.Bounds()
	im := &pdfImage{w: b.Dx(), h: b.Dy(), src: img, rgb: make([]byte, 0, b.Dx()*b.Dy()*3)}
	alpha := make([]byte, 0, b.Dx()*b.Dy())
	opaque := true
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a < 0xffff {
				opaque = false
			}
			if a > 0 {
				// Un-premultiply, so a soft edge keeps its colour.
				r, g, bl = r*0xffff/a, g*0xffff/a, bl*0xffff/a
			}
			im.rgb = append(im.rgb, byte(r>>8), byte(g>>8), byte(bl>>8)) // #nosec G115 -- 16-bit colour to 8
			alpha = append(alpha, byte(a>>8))                            // #nosec G115 -- 16-bit alpha to 8
		}
	}
	if !opaque {
		im.alpha = alpha
	}
	return im
}

func (im *pdfImage) write(w *writer) {
	mask := ""
	if im.alpha != nil {
		mask = fmt.Sprintf("/SMask %d 0 R", im.mask)
		w.setStream(im.mask, fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8", im.w, im.h), im.alpha)
	}
	w.setStream(im.id, fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 %s", im.w, im.h, mask), im.rgb)
}
