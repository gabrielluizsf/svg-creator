package check

import (
	"fmt"
	"strings"

	"github.com/gabrielluizsf/svg-creator/internal/draw"
)

// Options of a check.
type Options struct {
	Loose map[string]bool // parts meant to float
}

// Result is what a check found.
type Result struct {
	Problems []string
	Notes    []string // may be right or wrong: only who asked for the drawing knows
	Picture  string
}

// Report measures the drawing.
func Report(d draw.Drawing, o Options) Result {
	v := look(d)
	problems := v.framing()
	problems = append(problems, v.hidden()...)
	problems = append(problems, v.floating(o.Loose)...)
	problems = append(problems, v.contrast()...)
	return Result{problems, v.gaps(), v.picture()}
}

// Boxes lists where each part ended up, in canvas units.
func Boxes(d draw.Drawing) string {
	v := look(d)
	k := d.W / float64(v.w)
	var b strings.Builder
	for i, p := range v.parts {
		if p.area == 0 {
			continue
		}
		fmt.Fprintf(&b, "  %c %-20s x %.0f..%.0f  y %.0f..%.0f\n", letter(i), p.id,
			float64(p.x0)*k, float64(p.x1)*k, float64(p.y0)*k, float64(p.y1)*k)
	}
	return b.String()
}
