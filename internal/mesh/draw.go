package mesh

import (
	"errors"
	"math"
	"sort"

	"github.com/gabrielluizsf/svg-creator/internal/draw"
	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// Style is how the drawing looks.
type Style struct {
	Tones      int     // 1 flat, 2 adds shadow, 3 adds shadow and highlight
	Line       float64 // width of a dark line around each object, or 0
	Background *draw.Color
}

const (
	grid = 1536 // pixels on the longer side while looking
	seam = 1.0  // canvas units objects grow so that no gap shows between them
)

// Draw makes the flat drawing.
func (m Mesh) Draw(style Style) (draw.Drawing, error) {
	d := draw.Drawing{W: m.Width, H: m.Height, Background: style.Background}
	w := int(grid * m.Width / max(m.Width, m.Height))
	s := m.look(w, unit([3]float64{-0.5, 0.62, 0.6}))
	k := m.Width / float64(w)
	for _, i := range s.farFirst(len(m.Objects)) {
		o := m.Objects[i]
		all := s.outline(k, func(p int) bool { return s.object[p] == int32(i) })
		if len(all) == 0 {
			continue
		}
		base := len(d.Layers)
		d.Layers = append(d.Layers, draw.Layer{Part: o.Name, Paths: all, Fill: o.fill, Grow: seam * m.Width / 512, Opacity: 1, Clip: -1})
		tone := func(on bool, by float64, in func(light float32) bool) {
			if !on {
				return
			}
			if paths := s.outline(k, func(p int) bool { return s.object[p] == int32(i) && in(s.light[p]) }); len(paths) > 0 {
				d.Layers = append(d.Layers, draw.Layer{Part: o.Name, Paths: paths, Fill: o.fill.Lighten(by), Grow: seam * m.Width / 512, Opacity: 1, Clip: base})
			}
		}
		tone(style.Tones >= 2, -0.09, func(l float32) bool { return l < 0.28 })
		tone(style.Tones >= 3, 0.06, func(l float32) bool { return l > 0.86 })
		if style.Line > 0 {
			d.Layers = append(d.Layers, draw.Layer{Part: o.Name, Paths: all, Fill: o.fill.Lighten(-0.28), Stroke: style.Line, Opacity: 1, Clip: -1})
		}
	}
	if len(d.Layers) == 0 {
		return d, errors.New("the camera sees no object")
	}
	return d, nil
}

// outline draws around the pixels that pass the test, in canvas units.
func (s scan) outline(k float64, test func(pixel int) bool) []geom.Path {
	mark := make([]bool, len(s.object))
	for i := range mark {
		mark[i] = test(i)
	}
	var out []geom.Path
	for _, loop := range contours(mark, s.w, s.h) {
		out = append(out, geom.FitLoop(relax(loop, 6), 0.9).Transform(geom.Mat{A: k, D: k}))
	}
	return out
}

// farFirst orders the objects by the mean depth of what is seen of them.
func (s scan) farFirst(n int) []int {
	sum, count := make([]float64, n), make([]float64, n)
	for i, o := range s.object {
		if o >= 0 {
			sum[o] += s.depth[i]
			count[o]++
		}
	}
	var order []int
	for i := range n {
		if count[i] > 0 {
			sum[i] /= count[i]
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return sum[order[a]] > sum[order[b]] })
	return order
}

func unit(v [3]float64) [3]float64 {
	l := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	return [3]float64{v[0] / l, v[1] / l, v[2] / l}
}
