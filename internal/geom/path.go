package geom

import "math"

// Seg goes from the previous point to P: a cubic, or a straight line.
type Seg struct {
	C1, C2, P Pt
	Line      bool
}

// Path is one outline.
type Path struct {
	Start  Pt
	Segs   []Seg
	Closed bool
}

// Transform returns the path with every point moved by m.
func (p Path) Transform(m Mat) Path {
	out := Path{Start: m.Apply(p.Start), Segs: make([]Seg, len(p.Segs)), Closed: p.Closed}
	for i, s := range p.Segs {
		out.Segs[i] = Seg{m.Apply(s.C1), m.Apply(s.C2), m.Apply(s.P), s.Line}
	}
	return out
}

// Flatten turns the path into points no further than about tol from the curve.
func (p Path) Flatten(tol float64) []Pt {
	pts := []Pt{p.Start}
	at := p.Start
	for _, s := range p.Segs {
		if s.Line {
			pts = append(pts, s.P)
			at = s.P
			continue
		}
		bend := math.Max(at.Sub(s.C1.Mul(2)).Add(s.C2).Len(), s.C1.Sub(s.C2.Mul(2)).Add(s.P).Len())
		n := int(math.Ceil(math.Sqrt(0.75 * bend / tol)))
		n = min(max(n, 1), 200)
		for i := 1; i <= n; i++ {
			pts = append(pts, Bezier(at, s.C1, s.C2, s.P, float64(i)/float64(n)))
		}
		at = s.P
	}
	return pts
}

// Bezier is the point at t of a cubic.
func Bezier(a, b, c, d Pt, t float64) Pt {
	u := 1 - t
	return a.Mul(u * u * u).Add(b.Mul(3 * u * u * t)).Add(c.Mul(3 * u * t * t)).Add(d.Mul(t * t * t))
}

// Area is the signed area of a closed run of points.
func Area(pts []Pt) float64 {
	sum := 0.0
	for i, p := range pts {
		sum += p.Cross(pts[(i+1)%len(pts)])
	}
	return sum / 2
}

// Oriented returns the path running so that its area is positive: copies made
// by a mirror then add up with the original where they overlap.
func (p Path) Oriented() Path {
	if !p.Closed || Area(p.Flatten(1)) >= 0 {
		return p
	}
	return p.Reverse()
}

// Reverse runs the path backwards.
func (p Path) Reverse() Path {
	if len(p.Segs) == 0 {
		return p
	}
	out := Path{Start: p.Segs[len(p.Segs)-1].P, Closed: p.Closed}
	for i := len(p.Segs) - 1; i >= 0; i-- {
		to := p.Start
		if i > 0 {
			to = p.Segs[i-1].P
		}
		s := p.Segs[i]
		out.Segs = append(out.Segs, Seg{s.C2, s.C1, to, s.Line})
	}
	return out
}
