package draw

import (
	"math"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// addStroke covers a round line along the points. Each pixel takes the
// nearest segment, so pieces that overlap do not add up at the edge.
func (m Mask) addStroke(pts []geom.Pt, closed bool, width float64) {
	r := width / 2
	thin := min(width, 1) // a line thinner than a pixel is a fainter one
	r = max(r, 0.5)
	count := len(pts) - 1
	if closed {
		count = len(pts)
	}
	for i := range count {
		a, b := pts[i], pts[(i+1)%len(pts)]
		along := b.Sub(a)
		size := along.Dot(along)
		reach := r + 1
		x0, x1 := pixels(a.X, b.X, reach, m.W)
		y0, y1 := pixels(a.Y, b.Y, reach, m.H)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := geom.Pt{X: float64(x) + 0.5, Y: float64(y) + 0.5}
				t := 0.0
				if size > 0 {
					t = min(max(p.Sub(a).Dot(along)/size, 0), 1)
				}
				cover := float32(min(r-p.Dist(a.Add(along.Mul(t)))+0.5, 1) * thin)
				if at := y*m.W + x; cover > m.A[at] {
					m.A[at] = cover
				}
			}
		}
	}
}

// pixels is the run of pixels within reach of both coordinates.
func pixels(a, b, reach float64, size int) (from, to int) {
	low := min(max(math.Floor(min(a, b)-reach), 0), float64(size))
	high := min(max(math.Ceil(max(a, b)+reach), 0), float64(size))
	return int(low), int(high)
}
