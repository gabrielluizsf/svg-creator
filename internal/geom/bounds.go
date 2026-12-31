package geom

import "math"

// Box is an axis-aligned rectangle.
type Box struct{ Min, Max Pt }

func (b Box) Size() Pt   { return b.Max.Sub(b.Min) }
func (b Box) Center() Pt { return Lerp(b.Min, b.Max, 0.5) }

// Bounds is the rectangle around all the paths.
func Bounds(paths []Path) Box {
	b := Box{Pt{math.Inf(1), math.Inf(1)}, Pt{math.Inf(-1), math.Inf(-1)}}
	for _, p := range paths {
		for _, q := range p.Flatten(0.5) {
			b.Min = Pt{math.Min(b.Min.X, q.X), math.Min(b.Min.Y, q.Y)}
			b.Max = Pt{math.Max(b.Max.X, q.X), math.Max(b.Max.Y, q.Y)}
		}
	}
	return b
}
