package check

import (
	"fmt"
	"sort"
	"strings"
)

// gaps finds small spots of empty canvas closed in by parts: an open beak
// nobody asked for, or an arm that does not reach the body.
func (v *view) gaps() []string {
	seen := make([]bool, len(v.owner))
	var out []string
	for start, o := range v.owner {
		if o >= 0 || seen[start] {
			continue
		}
		seen[start] = true
		area, open := 0, false
		x0, y0, x1, y1 := v.w, v.h, 0, 0
		around := map[int]int{}
		for next := []int{start}; len(next) > 0; {
			k := next[len(next)-1]
			next = next[:len(next)-1]
			x, y := k%v.w, k/v.w
			area++
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1)
			for _, step := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				xx, yy := x+step[0], y+step[1]
				if xx < 0 || yy < 0 || xx >= v.w || yy >= v.h {
					open = true
					continue
				}
				n := yy*v.w + xx
				if v.owner[n] >= 0 {
					around[v.owner[n]]++
				} else if !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		if open || area < len(v.owner)/7000 || area > len(v.owner)/25 {
			continue
		}
		k := v.d.W / float64(v.w)
		out = append(out, fmt.Sprintf("the background shows through a hole between %s, at x %.0f..%.0f y %.0f..%.0f; if nobody would expect it there, close it",
			v.names(around), float64(x0)*k, float64(x1)*k, float64(y0)*k, float64(y1)*k))
	}
	return out
}

// names lists the 3 parts with the most border, the most first.
func (v *view) names(border map[int]int) string {
	var order []int
	for i := range border {
		order = append(order, i)
	}
	sort.Slice(order, func(a, b int) bool {
		if border[order[a]] != border[order[b]] {
			return border[order[a]] > border[order[b]]
		}
		return order[a] < order[b]
	})
	var names []string
	for _, i := range order[:min(len(order), 3)] {
		names = append(names, v.parts[i].id)
	}
	return strings.Join(names, ", ")
}
