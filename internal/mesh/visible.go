package mesh

import "math"

// scan is what the camera sees at each pixel.
type scan struct {
	w, h   int
	object []int32   // -1 where there is nothing
	light  []float32 // how much the surface faces the light, -1 to 1
	depth  []float64
}

// look finds the nearest surface at each pixel of a grid w pixels wide.
func (m Mesh) look(w int, light [3]float64) scan {
	k := float64(w) / m.Width
	s := scan{w: w, h: max(int(math.Round(m.Height*k)), 1)}
	n := s.w * s.h
	s.object, s.light, s.depth = make([]int32, n), make([]float32, n), make([]float64, n)
	for i := range n {
		s.object[i], s.depth[i] = -1, math.Inf(1)
	}
	for i, o := range m.Objects {
		for t := 0; t < len(o.P); t += 9 {
			s.triangle(int32(i), o.P[t:t+9], o.N[t:t+9], k, light)
		}
	}
	return s
}

func (s *scan) triangle(object int32, p, n []float64, k float64, light [3]float64) {
	ax, ay, bx, by, cx, cy := p[0]*k, p[1]*k, p[3]*k, p[4]*k, p[6]*k, p[7]*k
	area := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
	if math.Abs(area) < 1e-9 {
		return
	}
	var lit [3]float64
	for i := range lit {
		q := n[i*3 : i*3+3]
		size := math.Sqrt(q[0]*q[0] + q[1]*q[1] + q[2]*q[2])
		if size > 1e-9 {
			lit[i] = (q[0]*light[0] + q[1]*light[1] + q[2]*light[2]) / size
		}
	}
	x0, x1 := max(int(min(ax, bx, cx)), 0), min(int(max(ax, bx, cx))+1, s.w)
	y0, y1 := max(int(min(ay, by, cy)), 0), min(int(max(ay, by, cy))+1, s.h)
	for y := y0; y < y1; y++ {
		py := float64(y) + 0.5
		for x := x0; x < x1; x++ {
			px := float64(x) + 0.5
			u := ((bx-px)*(cy-py) - (by-py)*(cx-px)) / area
			v := ((cx-px)*(ay-py) - (cy-py)*(ax-px)) / area
			w := 1 - u - v
			if u < 0 || v < 0 || w < 0 {
				continue
			}
			i := y*s.w + x
			if z := u*p[2] + v*p[5] + w*p[8]; z < s.depth[i] {
				s.depth[i] = z
				s.object[i] = object
				s.light[i] = float32(u*lit[0] + v*lit[1] + w*lit[2])
			}
		}
	}
}
