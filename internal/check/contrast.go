package check

import (
	"fmt"

	"github.com/gabrielluizsf/svg-creator/internal/draw"
)

// contrast finds parts that melt into what is around them: most of their
// visible border faces a color too close to theirs.
func (v *view) contrast() []string {
	var out []string
	for i, p := range v.parts {
		l := v.d.Layers[p.layer]
		if l.To != nil || p.visible == 0 {
			continue
		}
		border, facing := 0, map[int]int{}
		for y := p.y0; y < p.y1; y++ {
			for x := p.x0; x < p.x1; x++ {
				if v.owner[y*v.w+x] != i {
					continue
				}
				for _, step := range [4][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
					xx, yy := x+step[0], y+step[1]
					if xx < 0 || yy < 0 || xx >= v.w || yy >= v.h {
						continue
					}
					if o := v.owner[yy*v.w+xx]; o != i {
						border++
						facing[o]++
					}
				}
			}
		}
		for j, q := range v.parts {
			if border == 0 || facing[j]*10 < border*7 || v.d.Layers[q.layer].To != nil {
				continue
			}
			if draw.Distance(v.tone(p), v.tone(q)) < 0.045 {
				out = append(out, fmt.Sprintf("%s: melts into %s, their colors are almost equal; make one darker or lighter, or give it a shade", p.id, q.id))
			}
		}
	}
	return out
}

// tone is the main color of a part: the lighter of its first two layers, as
// one of them may be the shadow.
func (v *view) tone(p *part) draw.Color {
	c := v.d.Layers[p.layer].Fill
	if next := p.layer + 1; next < len(v.d.Layers) && v.d.Layers[next].Part == p.id {
		if o := v.d.Layers[next].Fill; o.Lab().L > c.Lab().L {
			c = o
		}
	}
	return c
}
