package geom

import "math"

// Mat is the affine transform x' = A*x + C*y + E, y' = B*x + D*y + F.
type Mat struct{ A, B, C, D, E, F float64 }

func Identity() Mat              { return Mat{A: 1, D: 1} }
func Translate(x, y float64) Mat { return Mat{A: 1, D: 1, E: x, F: y} }
func MirrorX(axis float64) Mat   { return Mat{A: -1, D: 1, E: 2 * axis} }

// Apply transforms one point.
func (m Mat) Apply(p Pt) Pt {
	return Pt{m.A*p.X + m.C*p.Y + m.E, m.B*p.X + m.D*p.Y + m.F}
}

// Around rotates by degrees and scales, both about the pivot.
func Around(pivot Pt, degrees, scale float64) Mat {
	s, c := math.Sincos(degrees * math.Pi / 180)
	m := Mat{A: c * scale, B: s * scale, C: -s * scale, D: c * scale}
	q := m.Apply(pivot)
	m.E, m.F = pivot.X-q.X, pivot.Y-q.Y
	return m
}
