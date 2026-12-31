package check

import (
	"fmt"
	"math"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// framing checks the whole against the canvas: cut parts, size and centering.
func (v *view) framing() []string {
	var out []string
	x0, y0, x1, y1 := v.w, v.h, 0, 0
	for _, p := range v.parts {
		l := v.d.Layers[p.layer]
		box := geom.Bounds(l.Paths)
		grow := l.Stroke / 2
		over := max(-(box.Min.X - grow), -(box.Min.Y - grow), box.Max.X+grow-v.d.W, box.Max.Y+grow-v.d.H)
		full := box.Min.X <= 0 && box.Max.X >= v.d.W // a floor or sky, cut on purpose
		if l.Clip < 0 && !full && over > 0.01*v.d.W {
			out = append(out, fmt.Sprintf("%s: goes %.0f units past the edge of the canvas and is cut", p.id, over))
		}
		if full || p.area == 0 {
			continue
		}
		x0, y0, x1, y1 = min(x0, p.x0), min(y0, p.y0), max(x1, p.x1), max(y1, p.y1)
	}
	if x1 <= x0 || y1 <= y0 {
		return out
	}
	wide, tall := float64(x1-x0)/float64(v.w), float64(y1-y0)/float64(v.h)
	if max(wide, tall) < 0.7 {
		out = append(out, fmt.Sprintf("the drawing is small: it uses %.0f%% x %.0f%% of the canvas; aim at 80 to 90%%", wide*100, tall*100))
	}
	dx := (float64(x0+x1)/2 - float64(v.w)/2) / float64(v.w)
	dy := (float64(y0+y1)/2 - float64(v.h)/2) / float64(v.h)
	if math.Abs(dx) > 0.06 || math.Abs(dy) > 0.06 {
		out = append(out, fmt.Sprintf("the drawing is off center: move everything by [%.0f, %.0f]", -dx*v.d.W, -dy*v.d.H))
	}
	return out
}
