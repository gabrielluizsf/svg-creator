package scene

import (
	"errors"
	"fmt"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// copies turns, mirrors, repeats and groups the outline of a part.
func (p Part) copies(outline geom.Path, groups map[string]Group) ([]geom.Path, error) {
	paths := []geom.Path{outline}
	if p.Rotate != 0 {
		center := geom.Bounds(paths).Center()
		paths[0] = outline.Transform(geom.Around(center, p.Rotate, 1))
	}
	if p.Mirror != nil {
		if err := inRange(*p.Mirror); err != nil {
			return nil, err
		}
		paths = append(paths, paths[0].Transform(geom.MirrorX(*p.Mirror)))
	}
	if r := p.Repeat; r != nil {
		if r.Count < 2 || r.Count > maxRepeat {
			return nil, fmt.Errorf("repeat count must be 2 to %d", maxRepeat)
		}
		if err := inRange(r.Around[0], r.Around[1]); err != nil {
			return nil, err
		}
		one := paths
		for i := 1; i < r.Count; i++ {
			turn := geom.Around(pt(r.Around), 360*float64(i)/float64(r.Count), 1)
			for _, q := range one {
				paths = append(paths, q.Transform(turn))
			}
		}
	}
	if p.Group != "" {
		g, ok := groups[p.Group]
		if !ok {
			return nil, fmt.Errorf("group %q is not in \"groups\"", p.Group)
		}
		m, err := g.matrix()
		if err != nil {
			return nil, fmt.Errorf("group %q: %w", p.Group, err)
		}
		for i := range paths {
			paths[i] = paths[i].Transform(m)
		}
	}
	for i := range paths {
		paths[i] = paths[i].Oriented()
	}
	return paths, nil
}

func (g Group) matrix() (geom.Mat, error) {
	scale := g.Scale
	if scale == 0 {
		scale = 1
	}
	if scale < 0.01 || scale > 100 {
		return geom.Mat{}, errors.New("scale must be 0.01 to 100")
	}
	if err := inRange(g.Move[0], g.Move[1], g.Rotate); err != nil {
		return geom.Mat{}, err
	}
	var pivot geom.Pt
	if g.Pivot != nil {
		pivot = pt(*g.Pivot)
		if err := inRange(pivot.X, pivot.Y); err != nil {
			return geom.Mat{}, err
		}
	} else if scale != 1 || g.Rotate != 0 {
		return geom.Mat{}, errors.New("needs a \"pivot\" [x, y] to rotate or scale about")
	}
	m := geom.Around(pivot, g.Rotate, scale)
	m.E += g.Move[0]
	m.F += g.Move[1]
	return m, nil
}
