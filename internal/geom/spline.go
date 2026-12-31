package geom

import "math"

// Knot is a point a curve goes through. Smooth 1 rounds it, 0 makes a corner.
type Knot struct {
	Pt
	Smooth float64
}

// Spline is a centripetal Catmull-Rom curve through the knots: it does not
// loop or overshoot when the knots are unevenly spaced.
func Spline(k []Knot, closed bool) Path {
	n := len(k)
	at := func(i int) Pt {
		if closed {
			return k[(i+n)%n].Pt
		}
		return k[min(max(i, 0), n-1)].Pt
	}
	out := Path{Start: k[0].Pt, Closed: closed}
	count := n - 1
	if closed {
		count = n
	}
	for i := range count {
		a, b := at(i), at(i+1)
		t1 := tangent(at(i-1), a, b).Mul(k[i].Smooth)
		t2 := tangent(at(i+2), b, a).Mul(k[(i+1)%n].Smooth)
		out.Segs = append(out.Segs, Seg{C1: a.Add(t1), C2: b.Add(t2), P: b})
	}
	return out
}

// tangent is the control arm at p towards next, given the knot before it.
func tangent(prev, p, next Pt) Pt {
	d1, d2 := math.Sqrt(p.Dist(prev)), math.Sqrt(next.Dist(p))
	if d2 < 1e-9 {
		return Pt{}
	}
	if d1 < 1e-9 {
		return next.Sub(p).Mul(1.0 / 3)
	}
	v := p.Sub(prev).Mul(1 / d1).Sub(next.Sub(prev).Mul(1 / (d1 + d2))).Add(next.Sub(p).Mul(1 / d2))
	return v.Mul(d2 / 3)
}
