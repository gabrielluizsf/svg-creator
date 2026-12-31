package check

import (
	"fmt"
	"strings"
)

// floating finds parts that touch nothing of the main body: an ear beside the
// head, a leg under the belly with a gap.
func (v *view) floating(loose map[string]bool) []string {
	n := len(v.parts)
	root := make([]int, n)
	for i := range root {
		root[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if root[i] != i {
			root[i] = find(root[i])
		}
		return root[i]
	}
	const reach = 1 // pixels of gap that still count as touching
	for i, a := range v.parts {
		for j := range i {
			b := v.parts[j]
			if find(i) != find(j) && v.touch(a, b, reach) {
				root[find(i)] = find(j)
			}
		}
	}
	area := make([]float64, n)
	best := 0
	for i, p := range v.parts {
		r := find(i)
		area[r] += p.area
		if area[r] > area[best] {
			best = r
		}
	}
	names := map[int][]string{}
	var order []int
	for i, p := range v.parts {
		r := find(i)
		if r == best || p.area == 0 || loose[p.id] {
			continue
		}
		if names[r] == nil {
			order = append(order, r)
		}
		names[r] = append(names[r], p.id)
	}
	var out []string
	for _, r := range order {
		out = append(out, fmt.Sprintf("%s: floats, touching nothing of the main body; overlap it, or set \"loose\": true if it is meant", strings.Join(names[r], ", ")))
	}
	return out
}

func (v *view) touch(a, b *part, reach int) bool {
	for y := max(a.y0, b.y0-reach); y < min(a.y1, b.y1+reach); y++ {
		for x := max(a.x0, b.x0-reach); x < min(a.x1, b.x1+reach); x++ {
			if !a.mask[y*v.w+x] {
				continue
			}
			for yy := max(y-reach, 0); yy <= min(y+reach, v.h-1); yy++ {
				for xx := max(x-reach, 0); xx <= min(x+reach, v.w-1); xx++ {
					if b.mask[yy*v.w+xx] {
						return true
					}
				}
			}
		}
	}
	return false
}
