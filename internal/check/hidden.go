package check

import "fmt"

// hidden finds parts that cannot be seen, because others cover them, because
// what they stay inside is elsewhere, or because they are a speck.
func (v *view) hidden() []string {
	var out []string
	for _, p := range v.parts {
		l := v.d.Layers[p.layer]
		switch {
		case p.area == 0 && l.Clip >= 0:
			out = append(out, fmt.Sprintf("%s: nothing of it is inside %s; move it there", p.id, v.d.Layers[l.Clip].Part))
		case p.area == 0:
			out = append(out, p.id+": nothing of it is on the canvas")
		case l.Opacity >= 0.6 && p.visible < 0.08*p.area:
			out = append(out, p.id+": almost all of it is covered by parts drawn later; move it down the list or remove it")
		case p.area < 0.00007*float64(v.w*v.h):
			out = append(out, p.id+": it is a speck nobody will see; make it bigger or remove it")
		}
	}
	return out
}
