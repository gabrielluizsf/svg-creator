package scene

import (
	"errors"
	"fmt"

	"github.com/gabrielluizsf/svg-creator/internal/draw"
	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// Build makes the drawing. The first part is at the back.
func Build(s Scene, parts []Part) (draw.Drawing, error) {
	d := draw.Drawing{W: s.Size[0], H: s.Size[1]}
	if d.W < 1 || d.H < 1 || d.W > maxCanvas || d.H > maxCanvas {
		return d, fmt.Errorf("size must be [width, height], each 1 to %d", maxCanvas)
	}
	if ratio := d.W / d.H; ratio > 8 || ratio < 1.0/8 {
		return d, errors.New("one side of the canvas is over 8 times the other")
	}
	if s.Background != "" {
		c, err := s.color(s.Background)
		if err != nil {
			return d, fmt.Errorf("background: %w", err)
		}
		d.Background = &c
	}
	light := geom.Pt{X: -0.6, Y: -0.8}
	if s.Light != nil {
		light = pt(*s.Light).Unit()
	}
	base := map[string]int{} // the layer that stands for each part
	for _, p := range parts {
		if err := s.add(&d, base, p, light); err != nil {
			return d, fmt.Errorf("part %q: %w", p.ID, err)
		}
	}
	return d, nil
}

// add appends the layers of one part.
func (s Scene) add(d *draw.Drawing, base map[string]int, p Part, light geom.Pt) error {
	outline, err := p.outline()
	if err != nil {
		return err
	}
	paths, err := p.copies(outline, s.Groups)
	if err != nil {
		return err
	}
	l := draw.Layer{Part: p.ID, Paths: paths, Stroke: p.Stroke, Opacity: 1, Clip: -1}
	if l.Fill, err = s.color(p.Fill); err != nil {
		return fmt.Errorf("fill: %w", err)
	}
	if p.To != "" {
		c, err := s.color(p.To)
		if err != nil {
			return fmt.Errorf("to: %w", err)
		}
		l.To = &c
	}
	if p.Opacity != nil {
		if l.Opacity = *p.Opacity; l.Opacity <= 0 || l.Opacity > 1 {
			return errors.New("opacity must be over 0 and up to 1")
		}
	}
	if p.In != "" {
		i, ok := base[p.In]
		if !ok {
			return fmt.Errorf("in: %q must be a part that comes before this one", p.In)
		}
		if d.Layers[i].Stroke > 0 {
			return fmt.Errorf("in: %q is only a line and has no inside", p.In)
		}
		l.Clip = i
	}
	base[p.ID] = len(d.Layers)
	if p.Shade == 0 {
		d.Layers = append(d.Layers, l)
		return nil
	}
	if p.Shade < 0 || p.Shade > 0.5 || p.Stroke > 0 || l.Opacity < 1 {
		return errors.New("shade goes from 0 to 0.5, on a filled and opaque part")
	}
	d.Layers = append(d.Layers, shaded(l, p.Shade, light, len(d.Layers))...)
	return nil
}

// shaded is a part in two tones. A single outline is painted lit, and over it
// goes the shadow: everything outside the same outline moved to the light. The
// lit edge is then painted once and has no dark fringe. Copies may overlap,
// where that shadow would be wrong, so they are painted the other way round.
func shaded(l draw.Layer, amount float64, light geom.Pt, index int) []draw.Layer {
	over := l
	over.Clip = index
	over.Paths = make([]geom.Path, len(l.Paths))
	for i, p := range l.Paths {
		size := geom.Bounds([]geom.Path{p}).Size()
		move := light.Mul(amount * min(size.X, size.Y))
		over.Paths[i] = p.Transform(geom.Translate(move.X, move.Y))
	}
	if len(l.Paths) > 1 {
		return []draw.Layer{darker(l), over}
	}
	box := geom.Bounds(append(over.Paths, l.Paths...))
	size := box.Size()
	around := geom.Rect(box.Center(), size.X+4, size.Y+4, 0).Reverse()
	over.Paths = append(over.Paths, around)
	return []draw.Layer{l, darker(over)}
}

func darker(l draw.Layer) draw.Layer {
	l.Fill = l.Fill.Lighten(-0.09)
	if l.To != nil {
		c := l.To.Lighten(-0.09)
		l.To = &c
	}
	return l
}

// color looks a name up in the palette, or reads #RRGGBB.
func (s Scene) color(name string) (draw.Color, error) {
	if name == "" {
		return draw.Color{}, errors.New("a color is missing")
	}
	if name[0] == '#' {
		return draw.ParseColor(name)
	}
	v, ok := s.Palette[name]
	if !ok {
		return draw.Color{}, fmt.Errorf("color %q is not in the palette", name)
	}
	return draw.ParseColor(v)
}
