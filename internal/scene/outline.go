package scene

import (
	"errors"
	"fmt"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

// outline is the part's own shape, before it is turned, mirrored or repeated.
func (p Part) outline() (geom.Path, error) {
	var none geom.Path
	if err := p.checkFields(); err != nil {
		return none, err
	}
	switch p.Shape {
	case "ellipse":
		return geom.Ellipse(pt(*p.At), p.Size[0], p.Size[1]), nil
	case "box":
		return geom.Rect(pt(*p.At), p.Size[0], p.Size[1], p.Round), nil
	case "polygon":
		pts := make([]geom.Pt, len(p.Points))
		for i, q := range p.Points {
			pts[i] = geom.Pt{X: q[0], Y: q[1]}
		}
		return geom.Polygon(pts, p.Round), nil
	case "limb":
		joints := make([]geom.Joint, len(p.Points))
		for i, q := range p.Points {
			joints[i] = geom.Joint{Pt: geom.Pt{X: q[0], Y: q[1]}, R: q[2]}
		}
		return geom.Limb(joints), nil
	}
	knots := make([]geom.Knot, len(p.Points))
	for i, q := range p.Points {
		knots[i] = geom.Knot{Pt: geom.Pt{X: q[0], Y: q[1]}, Smooth: 1}
		if len(q) == 3 {
			knots[i].Smooth = q[2]
		}
	}
	return geom.Spline(knots, p.Shape == "blob" || p.Closed), nil
}

// checkFields refuses what the shape cannot be drawn from.
func (p Part) checkFields() error {
	least := map[string]int{"ellipse": 0, "box": 0, "polygon": 3, "blob": 3, "limb": 2, "line": 2}
	need, ok := least[p.Shape]
	if !ok {
		return fmt.Errorf("shape %q does not exist: use ellipse, box, polygon, blob, limb or line", p.Shape)
	}
	if need == 0 {
		if p.At == nil || p.Size == nil {
			return fmt.Errorf("%s needs \"at\" [center x, center y] and \"size\" [width, height]", p.Shape)
		}
		if p.Size[0] <= 0 || p.Size[1] <= 0 {
			return errors.New("size must be over 0")
		}
		if len(p.Points) > 0 {
			return fmt.Errorf("%s takes no points", p.Shape)
		}
		if err := inRange(p.At[0], p.At[1], p.Size[0], p.Size[1]); err != nil {
			return err
		}
	} else {
		if p.At != nil || p.Size != nil {
			return fmt.Errorf("%s is made of points, not of \"at\" and \"size\"", p.Shape)
		}
		if len(p.Points) < need || len(p.Points) > maxPoints {
			return fmt.Errorf("%s needs %d to %d points, got %d", p.Shape, need, maxPoints, len(p.Points))
		}
	}
	for i, q := range p.Points {
		if err := p.checkPoint(q); err != nil {
			return fmt.Errorf("point %d: %w", i+1, err)
		}
		if i > 0 && q[0] == p.Points[i-1][0] && q[1] == p.Points[i-1][1] {
			return fmt.Errorf("point %d is equal to the one before it", i+1)
		}
	}
	if p.Shape == "line" && p.Stroke <= 0 {
		return errors.New("a line needs \"stroke\", its width")
	}
	if p.Round < 0 || p.Stroke < 0 {
		return errors.New("round and stroke cannot be negative")
	}
	return inRange(p.Round, p.Stroke, p.Rotate)
}

func (p Part) checkPoint(q []float64) error {
	switch {
	case p.Shape == "limb" && len(q) != 3:
		return errors.New("a limb's point is [x, y, radius]")
	case p.Shape == "limb" && q[2] < 0:
		return errors.New("a radius cannot be negative")
	case p.Shape == "polygon" && len(q) != 2:
		return errors.New("a polygon's point is [x, y]")
	case len(q) != 2 && len(q) != 3:
		return errors.New("a point is [x, y] or [x, y, smooth]")
	case p.Shape != "limb" && len(q) == 3 && (q[2] < 0 || q[2] > 1):
		return errors.New("smooth goes from 0 (corner) to 1 (round)")
	}
	return inRange(q...)
}

func pt(v [2]float64) geom.Pt { return geom.Pt{X: v[0], Y: v[1]} }
