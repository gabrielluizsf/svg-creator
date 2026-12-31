// Package check measures a finished drawing and says what looks wrong, in
// words: a model that cannot see images still gets to correct itself.
package check

import (
	"github.com/gabrielluizsf/svg-creator/internal/draw"
)

// view is the drawing measured part by part.
type view struct {
	d     draw.Drawing
	w, h  int
	parts []*part
	owner []int // which part is seen at each pixel, or -1
}

type part struct {
	id             string
	layer          int // its first layer
	area, visible  float64
	x0, y0, x1, y1 int // of the pixels it covers, x1 and y1 past the end
	mask           []bool
}

const longSide = 384 // pixels

func look(d draw.Drawing) *view {
	w := max(int(longSide*d.W/max(d.W, d.H)), 1)
	v := &view{d: d, w: w}
	d.EachMask(w, func(i int, m draw.Mask) { v.add(i, m) })
	for _, o := range v.owner {
		if o >= 0 {
			v.parts[o].visible++
		}
	}
	return v
}

// add takes in one layer.
func (v *view) add(i int, m draw.Mask) {
	if v.owner == nil {
		v.h = m.H
		v.owner = make([]int, v.w*v.h)
		for k := range v.owner {
			v.owner[k] = -1
		}
	}
	l := v.d.Layers[i]
	var p *part
	if n := len(v.parts); n > 0 && v.parts[n-1].id == l.Part {
		p = v.parts[n-1]
	} else {
		p = &part{id: l.Part, layer: i, x0: v.w, y0: v.h, mask: make([]bool, v.w*v.h)}
		v.parts = append(v.parts, p)
	}
	for k, a := range m.A {
		if a < 0.35 || p.mask[k] {
			continue
		}
		x, y := k%v.w, k/v.w
		p.mask[k] = true
		p.area++
		p.x0, p.y0 = min(p.x0, x), min(p.y0, y)
		p.x1, p.y1 = max(p.x1, x+1), max(p.y1, y+1)
		if l.Opacity >= 0.6 {
			v.owner[k] = len(v.parts) - 1
		}
	}
}
