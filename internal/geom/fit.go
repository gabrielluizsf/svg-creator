package geom

import "math"

// tangentReach is how many points away the direction of the line is measured.
// Points that come from pixels need a long arm: a short one reads the stairs.
const tangentReach = 12

// FitLoop draws a closed run of points with few curves, no point further than
// about tol from them. Sharp turns stay sharp.
func FitLoop(pts []Pt, tol float64) Path {
	corners := findCorners(pts)
	n := len(pts)
	at := func(i int) Pt { return pts[((i%n)+n)%n] }
	if len(corners) == 0 {
		run := append(append([]Pt{}, pts...), pts[0])
		dir := at(tangentReach).Sub(at(-tangentReach)).Unit()
		return Path{Start: pts[0], Closed: true, Segs: fit(run, dir, dir.Mul(-1), tol, 0)}
	}
	out := Path{Start: pts[corners[0]], Closed: true}
	for i, from := range corners {
		to := corners[(i+1)%len(corners)]
		if to <= from {
			to += n
		}
		run := make([]Pt, 0, to-from+1)
		for k := from; k <= to; k++ {
			run = append(run, at(k))
		}
		reach := min(tangentReach/2, len(run)-1)
		a := run[reach].Sub(run[0]).Unit()
		b := run[len(run)-1-reach].Sub(run[len(run)-1]).Unit()
		out.Segs = append(out.Segs, fit(run, a, b, tol, 0)...)
	}
	return out
}

// findCorners returns, in order, the points where the loop turns sharply.
func findCorners(pts []Pt) []int {
	const reach = 8
	n := len(pts)
	if n < 4*reach {
		return nil
	}
	angle := make([]float64, n)
	for i, p := range pts {
		a, b := p.Sub(pts[(i+n-reach)%n]), pts[(i+reach)%n].Sub(p)
		angle[i] = math.Abs(math.Atan2(a.Cross(b), a.Dot(b)))
	}
	var out []int
	for i, v := range angle {
		best := v > 50*math.Pi/180
		for k := 1; k <= reach && best; k++ {
			best = v > angle[(i+n-k)%n] && v >= angle[(i+k)%n]
		}
		if best {
			out = append(out, i)
		}
	}
	return out
}

// fit is Schneider's method: one cubic by least squares, and where it is not
// close enough, two.
func fit(pts []Pt, t1, t2 Pt, tol float64, depth int) []Seg {
	first, last := pts[0], pts[len(pts)-1]
	if len(pts) <= 2 {
		return []Seg{{P: last, Line: true}}
	}
	if straight(pts, tol*0.6) {
		return []Seg{{P: last, Line: true}}
	}
	u := lengths(pts)
	var c [4]Pt
	worst, split := math.Inf(1), len(pts)/2
	for range 12 {
		c = leastSquares(pts, u, t1, t2)
		worst, split = 0, len(pts)/2
		for i := 1; i < len(pts)-1; i++ {
			if d := Bezier(c[0], c[1], c[2], c[3], u[i]).Dist(pts[i]); d > worst {
				worst, split = d, i
			}
		}
		if worst <= tol {
			return []Seg{{C1: c[1], C2: c[2], P: last}}
		}
		if worst > tol*12 {
			break
		}
		for i := range u {
			u[i] = nearer(c, pts[i], u[i])
		}
	}
	if depth > 24 || len(pts) < 5 {
		return []Seg{{C1: Lerp(first, last, 1.0/3), C2: Lerp(first, last, 2.0/3), P: last}}
	}
	split = min(max(split, 2), len(pts)-3)
	reach := min(tangentReach, split, len(pts)-1-split)
	mid := pts[split-reach].Sub(pts[split+reach]).Unit()
	return append(fit(pts[:split+1], t1, mid, tol, depth+1), fit(pts[split:], mid.Mul(-1), t2, tol, depth+1)...)
}

func straight(pts []Pt, tol float64) bool {
	a := pts[0]
	dir := pts[len(pts)-1].Sub(a).Unit()
	if dir == (Pt{}) {
		return false
	}
	for _, p := range pts {
		if math.Abs(dir.Cross(p.Sub(a))) > tol {
			return false
		}
	}
	return true
}

// lengths places each point from 0 to 1 by the distance walked to it.
func lengths(pts []Pt) []float64 {
	u := make([]float64, len(pts))
	for i := 1; i < len(pts); i++ {
		u[i] = u[i-1] + pts[i].Dist(pts[i-1])
	}
	for i := range u {
		u[i] /= u[len(u)-1]
	}
	return u
}

// leastSquares finds how long the two arms of the cubic should be.
func leastSquares(pts []Pt, u []float64, t1, t2 Pt) [4]Pt {
	a, d := pts[0], pts[len(pts)-1]
	var c00, c01, c11, x0, x1 float64
	for i, p := range pts {
		t, s := u[i], 1-u[i]
		b1, b2 := 3*s*s*t, 3*s*t*t
		v1, v2 := t1.Mul(b1), t2.Mul(b2)
		rest := p.Sub(a.Mul(s*s*s + b1)).Sub(d.Mul(t*t*t + b2))
		c00 += v1.Dot(v1)
		c01 += v1.Dot(v2)
		c11 += v2.Dot(v2)
		x0 += v1.Dot(rest)
		x1 += v2.Dot(rest)
	}
	det := c00*c11 - c01*c01
	chord := a.Dist(d)
	l1, l2 := chord/3, chord/3
	if math.Abs(det) > 1e-9 {
		p, q := (x0*c11-x1*c01)/det, (c00*x1-c01*x0)/det
		if p > chord*0.01 && q > chord*0.01 {
			l1, l2 = p, q
		}
	}
	return [4]Pt{a, a.Add(t1.Mul(l1)), d.Add(t2.Mul(l2)), d}
}

// nearer moves u one Newton step to the spot of the curve closest to p.
func nearer(c [4]Pt, p Pt, u float64) float64 {
	s := 1 - u
	d := Bezier(c[0], c[1], c[2], c[3], u).Sub(p)
	d1 := c[1].Sub(c[0]).Mul(3 * s * s).Add(c[2].Sub(c[1]).Mul(6 * s * u)).Add(c[3].Sub(c[2]).Mul(3 * u * u))
	d2 := c[2].Sub(c[1].Mul(2)).Add(c[0]).Mul(6 * s).Add(c[3].Sub(c[2].Mul(2)).Add(c[1]).Mul(6 * u))
	below := d1.Dot(d1) + d.Dot(d2)
	if math.Abs(below) < 1e-12 {
		return u
	}
	return min(max(u-d.Dot(d1)/below, 0), 1)
}
