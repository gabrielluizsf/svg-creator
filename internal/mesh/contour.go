package mesh

import "github.com/gabrielluizsf/svg-creator/internal/geom"

// contours walks the borders of the marked pixels. Outer borders run one way
// and holes the other. Thin or tiny specks are left out.
func contours(mark []bool, w, h int) [][]geom.Pt {
	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h && mark[y*w+x] }
	stride := w + 1
	exits := make([]uint8, stride*(h+1)) // border steps that leave each corner
	for y := range h {
		for x := range w {
			if !mark[y*w+x] {
				continue
			}
			if !in(x, y-1) {
				exits[y*stride+x] |= 1 // right, along the top
			}
			if !in(x+1, y) {
				exits[y*stride+x+1] |= 2 // down
			}
			if !in(x, y+1) {
				exits[(y+1)*stride+x+1] |= 4 // left
			}
			if !in(x-1, y) {
				exits[(y+1)*stride+x] |= 8 // up
			}
		}
	}
	step := [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	var out [][]geom.Pt
	for start := range exits {
		for exits[start] != 0 {
			var loop []geom.Pt
			at, dir := start, -1
			for exits[at] != 0 {
				dir = turn(exits[at], dir)
				exits[at] &^= 1 << dir
				x, y := at%stride, at/stride
				loop = append(loop, geom.Pt{X: float64(x) + float64(step[dir][0])/2, Y: float64(y) + float64(step[dir][1])/2})
				at += step[dir][0] + step[dir][1]*stride
				if at == start && exits[at] == 0 {
					break
				}
			}
			area := geom.Area(loop)
			if area < 0 {
				area = -area
			}
			if area > 40 && area > 1.5*float64(len(loop)) {
				out = append(out, loop)
			}
		}
	}
	return out
}

// turn picks the next step: right first, so that pixels that only touch by a
// corner stay apart.
func turn(exits uint8, dir int) int {
	if dir < 0 {
		dir = 0
	}
	for _, d := range [4]int{(dir + 1) % 4, dir, (dir + 3) % 4, (dir + 2) % 4} {
		if exits&(1<<d) != 0 {
			return d
		}
	}
	return dir
}

// relax smooths the stairs of the pixels.
func relax(loop []geom.Pt, times int) []geom.Pt {
	n := len(loop)
	for range times {
		next := make([]geom.Pt, n)
		for i, p := range loop {
			next[i] = p.Mul(2).Add(loop[(i+n-1)%n]).Add(loop[(i+1)%n]).Mul(0.25)
		}
		loop = next
	}
	return loop
}
