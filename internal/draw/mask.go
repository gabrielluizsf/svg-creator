package draw

import (
	"math"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// Mask is how much of each pixel a shape covers, from 0 to 1.
type Mask struct {
	W, H int
	A    []float32
}

// newMask covers the pixels inside closed runs of points. Every edge adds its
// signed area to the pixels it crosses, and a running sum along each row fills
// the inside: exact edges, with no sampling.
func newMask(w, h int, loops [][]geom.Pt) Mask {
	stride := w + 2
	acc := make([]float32, stride*h)
	for _, loop := range loops {
		for i, p := range loop {
			addClipped(acc, stride, w, h, p, loop[(i+1)%len(loop)])
		}
	}
	m := Mask{w, h, make([]float32, w*h)}
	for y := range h {
		sum := float32(0)
		row := acc[y*stride:]
		out := m.A[y*w : (y+1)*w]
		for x := range out {
			sum += row[x]
			v := sum
			if v < 0 {
				v = -v
			}
			if v > 1 {
				v = 1
			}
			if v > 0.002 {
				out[x] = v
			}
		}
	}
	return m
}

// addClipped cuts an edge at the left and right borders. What is outside is
// pressed on the border, so the inside still fills right.
func addClipped(acc []float32, stride, w, h int, p, q geom.Pt) {
	for _, x := range [2]float64{0, float64(w)} {
		if (p.X < x) != (q.X < x) && p.X != q.X {
			mid := geom.Pt{X: x, Y: p.Y + (q.Y-p.Y)*(x-p.X)/(q.X-p.X)}
			if math.Abs(p.X-x) > 1e-9 && math.Abs(q.X-x) > 1e-9 {
				addClipped(acc, stride, w, h, p, mid)
				addClipped(acc, stride, w, h, mid, q)
				return
			}
		}
	}
	p.X = min(max(p.X, 0), float64(w))
	q.X = min(max(q.X, 0), float64(w))
	addEdge(acc, stride, h, p, q)
}

// addEdge adds one edge with 0 <= x <= stride-2.
func addEdge(acc []float32, stride, h int, p, q geom.Pt) {
	if p.Y == q.Y {
		return
	}
	dir := 1.0
	if p.Y > q.Y {
		p, q, dir = q, p, -1
	}
	if q.Y <= 0 || p.Y >= float64(h) {
		return
	}
	slope := (q.X - p.X) / (q.Y - p.Y)
	x := p.X
	if p.Y < 0 {
		x -= p.Y * slope
	}
	limit := float64(stride - 2)
	for y := int(max(p.Y, 0)); y < min(h, int(math.Ceil(q.Y))); y++ {
		row := acc[y*stride : (y+1)*stride]
		dy := min(float64(y+1), q.Y) - max(float64(y), p.Y)
		next := min(max(x+slope*dy, 0), limit)
		d := dy * dir
		x0, x1 := min(x, next), max(x, next)
		first, last := math.Floor(x0), math.Ceil(x1)
		i, j := int(first), int(last)
		if j <= i+1 {
			mean := (x+next)/2 - first
			row[i] += float32(d - d*mean)
			row[i+1] += float32(d * mean)
		} else {
			s := 1 / (x1 - x0)
			f0 := x0 - first
			f1 := x1 - last + 1
			a0 := s * (1 - f0) * (1 - f0) / 2
			am := s * f1 * f1 / 2
			row[i] += float32(d * a0)
			if j == i+2 {
				row[i+1] += float32(d * (1 - a0 - am))
			} else {
				a1 := s * (1.5 - f0)
				row[i+1] += float32(d * (a1 - a0))
				for k := i + 2; k < j-1; k++ {
					row[k] += float32(d * s)
				}
				a2 := a1 + float64(j-i-3)*s
				row[j-1] += float32(d * (1 - a2 - am))
			}
			row[j] += float32(d * am)
		}
		x = next
	}
}
