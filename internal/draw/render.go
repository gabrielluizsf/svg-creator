package draw

import (
	"image"
	"math"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// EachMask measures the layers in order, clips applied, on a canvas w pixels
// wide. Only the masks that clip others are kept, so that hundreds of layers
// do not fill the memory.
func (d Drawing) EachMask(w int, see func(layer int, m Mask)) {
	scale := float64(w) / d.W
	h := d.height(w)
	kept := map[int]Mask{}
	for _, l := range d.Layers {
		if l.Clip >= 0 {
			kept[l.Clip] = Mask{}
		}
	}
	for i, l := range d.Layers {
		m := l.mask(w, h, scale)
		if l.Clip >= 0 {
			for k, v := range kept[l.Clip].A {
				m.A[k] *= v
			}
		}
		if _, clips := kept[i]; clips {
			kept[i] = m
		}
		see(i, m)
	}
}

// height is how many pixels tall the canvas is when it is w wide.
func (d Drawing) height(w int) int {
	return max(int(math.Round(d.H*float64(w)/d.W)), 1)
}

func (l Layer) mask(w, h int, scale float64) Mask {
	by := geom.Mat{A: scale, D: scale}
	lines := make([][]geom.Pt, len(l.Paths))
	for i, p := range l.Paths {
		lines[i] = p.Transform(by).Flatten(0.1)
	}
	var m Mask
	if l.Stroke > 0 {
		m = Mask{w, h, make([]float32, w*h)}
	} else {
		m = newMask(w, h, lines)
	}
	if width := (l.Stroke + l.Grow) * scale; width > 0 {
		for i, line := range lines {
			m.addStroke(line, l.Paths[i].Closed, width)
		}
	}
	return m
}

// Render paints the drawing w pixels wide; back shows where nothing is drawn.
func (d Drawing) Render(w int, back Color) *image.NRGBA {
	h := d.height(w)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	if d.Background != nil {
		back = *d.Background
	}
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = back.R, back.G, back.B, 255
	}
	d.EachMask(w, func(i int, m Mask) {
		l := d.Layers[i]
		box := geom.Bounds(l.Paths)
		for y := range h {
			c := l.colorAt((float64(y)+0.5)*d.H/float64(h), box)
			for x := range w {
				if a := float64(m.A[y*w+x]) * l.Opacity; a > 0 {
					p := img.Pix[(y*w+x)*4:]
					p[0], p[1], p[2] = mix(p[0], c.R, a), mix(p[1], c.G, a), mix(p[2], c.B, a)
				}
			}
		}
	})
	return img
}

func (l Layer) colorAt(y float64, box geom.Box) Color {
	if l.To == nil || box.Max.Y <= box.Min.Y {
		return l.Fill
	}
	t := min(max((y-box.Min.Y)/(box.Max.Y-box.Min.Y), 0), 1)
	return Color{mix(l.Fill.R, l.To.R, t), mix(l.Fill.G, l.To.G, t), mix(l.Fill.B, l.To.B, t)}
}

func mix(a, b uint8, t float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t))
}
