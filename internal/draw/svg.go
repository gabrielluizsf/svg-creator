package draw

import (
	"bytes"
	"fmt"
	"math"
	"strconv"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// SVG writes the drawing as a standalone file: only shapes, no scripts, no
// links and nothing loaded from outside.
func (d Drawing) SVG() []byte {
	var b, defs, body bytes.Buffer
	clips := map[int]bool{}
	if d.Background != nil {
		fmt.Fprintf(&body, "  <rect width=\"%s\" height=\"%s\" fill=\"%s\"/>\n", num(d.W), num(d.H), d.Background)
	}
	open := "" // the part whose group is open
	for i, l := range d.Layers {
		if l.Part != open {
			if open != "" {
				body.WriteString("  </g>\n")
			}
			fmt.Fprintf(&body, "  <g id=\"%s\">\n", l.Part)
			open = l.Part
		}
		d.writeClip(&defs, clips, l.Clip)
		paint := l.Fill.String()
		if l.To != nil {
			paint = fmt.Sprintf("url(#grad%d)", i)
			box := geom.Bounds(l.Paths)
			fmt.Fprintf(&defs, "    <linearGradient id=\"grad%d\" gradientUnits=\"userSpaceOnUse\" x1=\"0\" y1=\"%s\" x2=\"0\" y2=\"%s\"><stop stop-color=\"%s\"/><stop offset=\"1\" stop-color=\"%s\"/></linearGradient>\n",
				i, num(box.Min.Y), num(box.Max.Y), l.Fill, l.To)
		}
		body.WriteString("    <path")
		if l.Clip >= 0 {
			fmt.Fprintf(&body, " clip-path=\"url(#clip%d)\"", l.Clip)
		}
		if width := l.Stroke + l.Grow; width > 0 {
			fill := "none"
			if l.Stroke == 0 {
				fill = paint
			}
			fmt.Fprintf(&body, " fill=\"%s\" stroke=\"%s\" stroke-width=\"%s\" stroke-linecap=\"round\" stroke-linejoin=\"round\"", fill, paint, num(width))
		} else {
			fmt.Fprintf(&body, " fill=\"%s\"", paint)
		}
		if l.Opacity < 1 {
			fmt.Fprintf(&body, " opacity=\"%s\"", num(l.Opacity))
		}
		fmt.Fprintf(&body, " d=\"%s\"/>\n", PathData(l.Paths))
	}
	if open != "" {
		body.WriteString("  </g>\n")
	}
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %s %s\">\n", num(d.W), num(d.H))
	if defs.Len() > 0 {
		fmt.Fprintf(&b, "  <defs>\n%s  </defs>\n", defs.Bytes())
	}
	b.Write(body.Bytes())
	b.WriteString("</svg>\n")
	return b.Bytes()
}

// writeClip defines the clip made of a layer, and of what clips that layer.
func (d Drawing) writeClip(b *bytes.Buffer, done map[int]bool, i int) {
	if i < 0 || done[i] {
		return
	}
	done[i] = true
	l := d.Layers[i]
	d.writeClip(b, done, l.Clip)
	inside := ""
	if l.Clip >= 0 {
		inside = fmt.Sprintf(" clip-path=\"url(#clip%d)\"", l.Clip)
	}
	fmt.Fprintf(b, "    <clipPath id=\"clip%d\"%s><path d=\"%s\"/></clipPath>\n", i, inside, PathData(l.Paths))
}

// PathData writes outlines in the SVG path language.
func PathData(paths []geom.Path) string {
	var b []byte
	pair := func(p geom.Pt) {
		b = append(b, num(p.X)...)
		b = append(b, ' ')
		b = append(b, num(p.Y)...)
	}
	for _, p := range paths {
		b = append(b, 'M')
		pair(p.Start)
		for _, s := range p.Segs {
			if s.Line {
				b = append(b, 'L')
			} else {
				b = append(b, 'C')
				pair(s.C1)
				b = append(b, ' ')
				pair(s.C2)
				b = append(b, ' ')
			}
			pair(s.P)
		}
		if p.Closed {
			b = append(b, 'Z')
		}
	}
	return string(b)
}

// num writes a number with at most 2 decimals.
func num(v float64) string {
	v = math.Round(v*100) / 100
	if v == 0 {
		v = 0 // no "-0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
