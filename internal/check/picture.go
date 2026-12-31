package check

import "strings"

const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func letter(i int) byte { return letters[i%len(letters)] }

// picture shows in text which part is seen where. A character is about twice
// as tall as it is wide.
func (v *view) picture() string {
	cols := min(64, v.w)
	rows := min(max(cols*v.h/v.w/2, 1), 64)
	var b strings.Builder
	for r := range rows {
		line := make([]byte, cols)
		for c := range cols {
			line[c] = '.'
			if o := v.most(c*v.w/cols, r*v.h/rows, (c+1)*v.w/cols, (r+1)*v.h/rows); o >= 0 {
				line[c] = letter(o)
			}
		}
		b.WriteString("  ")
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// most is the part that fills most of a cell, or -1.
func (v *view) most(x0, y0, x1, y1 int) int {
	count := map[int]int{}
	best := -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			o := v.owner[y*v.w+x]
			count[o]++
			if count[o] > count[best] {
				best = o
			}
		}
	}
	return best
}
