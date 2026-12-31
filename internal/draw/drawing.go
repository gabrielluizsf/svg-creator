package draw

import "github.com/gabrielluizsf/svg-creator/internal/geom"

// Layer is one painted shape.
type Layer struct {
	Part    string // the part it belongs to; several layers may share one
	Paths   []geom.Path
	Fill    Color
	To      *Color  // bottom color of a vertical gradient that starts at Fill
	Stroke  float64 // over 0: only the line is painted, this wide
	Grow    float64 // widens a filled shape by a line of its own color
	Opacity float64
	Clip    int // index of the layer this one stays inside, or -1
}

// Drawing is a list of layers, the first at the back.
type Drawing struct {
	W, H       float64
	Background *Color
	Layers     []Layer
}
