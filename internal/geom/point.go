// Package geom holds the points, curves and outlines every drawing is made of.
package geom

import "math"

// Pt is a point or a vector.
type Pt struct{ X, Y float64 }

func (a Pt) Add(b Pt) Pt         { return Pt{a.X + b.X, a.Y + b.Y} }
func (a Pt) Sub(b Pt) Pt         { return Pt{a.X - b.X, a.Y - b.Y} }
func (a Pt) Mul(k float64) Pt    { return Pt{a.X * k, a.Y * k} }
func (a Pt) Dot(b Pt) float64    { return a.X*b.X + a.Y*b.Y }
func (a Pt) Cross(b Pt) float64  { return a.X*b.Y - a.Y*b.X }
func (a Pt) Len() float64        { return math.Hypot(a.X, a.Y) }
func (a Pt) Dist(b Pt) float64   { return a.Sub(b).Len() }
func Lerp(a, b Pt, t float64) Pt { return a.Add(b.Sub(a).Mul(t)) }

// Unit returns a with length 1, or zero if a has no length.
func (a Pt) Unit() Pt {
	l := a.Len()
	if l < 1e-12 {
		return Pt{}
	}
	return a.Mul(1 / l)
}
