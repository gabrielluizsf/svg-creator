package geom

// kappa places the arms of a cubic that draws a quarter of a circle.
const kappa = 0.5522847498

// Ellipse is an ellipse of the given full width and height.
func Ellipse(c Pt, w, h float64) Path {
	rx, ry := w/2, h/2
	kx, ky := rx*kappa, ry*kappa
	return Path{Start: Pt{c.X + rx, c.Y}, Closed: true, Segs: []Seg{
		{C1: Pt{c.X + rx, c.Y + ky}, C2: Pt{c.X + kx, c.Y + ry}, P: Pt{c.X, c.Y + ry}},
		{C1: Pt{c.X - kx, c.Y + ry}, C2: Pt{c.X - rx, c.Y + ky}, P: Pt{c.X - rx, c.Y}},
		{C1: Pt{c.X - rx, c.Y - ky}, C2: Pt{c.X - kx, c.Y - ry}, P: Pt{c.X, c.Y - ry}},
		{C1: Pt{c.X + kx, c.Y - ry}, C2: Pt{c.X + rx, c.Y - ky}, P: Pt{c.X + rx, c.Y}},
	}}
}

// Polygon joins the points with straight edges, its corners rounded by r.
func Polygon(pts []Pt, r float64) Path {
	n := len(pts)
	if r <= 0 {
		out := Path{Start: pts[0], Closed: true}
		for _, p := range pts[1:] {
			out.Segs = append(out.Segs, Seg{P: p, Line: true})
		}
		return out
	}
	var out Path
	for i, p := range pts {
		prev, next := pts[(i+n-1)%n], pts[(i+1)%n]
		in := p.Add(prev.Sub(p).Unit().Mul(min(r, p.Dist(prev)/2)))
		to := p.Add(next.Sub(p).Unit().Mul(min(r, p.Dist(next)/2)))
		if i == 0 {
			out.Start = in
		} else {
			out.Segs = append(out.Segs, Seg{P: in, Line: true})
		}
		out.Segs = append(out.Segs, Seg{C1: Lerp(in, p, kappa), C2: Lerp(to, p, kappa), P: to})
	}
	out.Closed = true
	return out
}

// Rect is a rectangle about c, its corners rounded by r.
func Rect(c Pt, w, h, r float64) Path {
	x, y := w/2, h/2
	return Polygon([]Pt{{c.X - x, c.Y - y}, {c.X + x, c.Y - y}, {c.X + x, c.Y + y}, {c.X - x, c.Y + y}}, r)
}
