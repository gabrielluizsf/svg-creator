package geom

import "math"

// Joint is a point of a limb's skeleton with the limb's radius there.
type Joint struct {
	Pt
	R float64
}

// Limb is the outline of a tapering tube along a skeleton: arms, legs, tails,
// necks, trunks. Its ends are round; a radius of 0 ends in a tip.
func Limb(joints []Joint) Path {
	knots := make([]Knot, len(joints))
	for i, j := range joints {
		knots[i] = Knot{j.Pt, 1}
	}
	line := Spline(knots, false)
	const steps = 6
	var left, right []Knot
	from := line.Start
	for i, s := range line.Segs {
		for k := range steps + 1 {
			if k == steps && i < len(line.Segs)-1 {
				continue // the next segment starts there
			}
			t := float64(k) / steps
			ahead := Bezier(from, s.C1, s.C2, s.P, math.Min(t+0.01, 1))
			behind := Bezier(from, s.C1, s.C2, s.P, math.Max(t-0.01, 0))
			dir := ahead.Sub(behind).Unit()
			ease := t * t * (3 - 2*t)
			r := joints[i].R + (joints[i+1].R-joints[i].R)*ease
			normal := Pt{-dir.Y, dir.X}.Mul(r)
			p := Bezier(from, s.C1, s.C2, s.P, t)
			left = append(left, Knot{p.Add(normal), 1})
			right = append(right, Knot{p.Sub(normal), 1})
		}
		from = s.P
	}
	last := joints[len(joints)-1]
	out := append([]Knot{}, left...)
	out = append(out, limbCap(last, left[len(left)-1].Pt)...)
	for i := len(right) - 1; i >= 0; i-- {
		out = append(out, right[i])
	}
	out = append(out, limbCap(joints[0], right[0].Pt)...)
	return Spline(dropRepeats(out), true).Oriented()
}

// limbCap is the half circle that closes an end, starting after side.
func limbCap(j Joint, side Pt) []Knot {
	if j.R < 0.5 {
		return []Knot{{j.Pt, 0}}
	}
	var out []Knot
	for _, turn := range []float64{-45, -90, -135} {
		out = append(out, Knot{Around(j.Pt, turn, 1).Apply(side), 1})
	}
	return out
}

// dropRepeats removes knots that sit on the one before; a tip's corner wins.
func dropRepeats(k []Knot) []Knot {
	out := k[:0:0]
	for _, q := range k {
		if len(out) > 0 && out[len(out)-1].Dist(q.Pt) < 0.05 {
			out[len(out)-1].Smooth = math.Min(out[len(out)-1].Smooth, q.Smooth)
			continue
		}
		out = append(out, q)
	}
	for len(out) > 1 && out[0].Dist(out[len(out)-1].Pt) < 0.05 {
		out[0].Smooth = math.Min(out[0].Smooth, out[len(out)-1].Smooth)
		out = out[:len(out)-1]
	}
	return out
}
