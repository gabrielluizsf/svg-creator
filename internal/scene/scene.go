// Package scene reads the description a model writes, made of named parts, and
// builds the drawing from it.
package scene

import "encoding/json"

// Scene is the whole description.
type Scene struct {
	Size       [2]float64        `json:"size"`
	Background string            `json:"background"`
	Light      *[2]float64       `json:"light"` // where the light comes from; default top left
	Palette    map[string]string `json:"palette"`
	Groups     map[string]Group  `json:"groups"`
	Parts      []json.RawMessage `json:"parts"`
}

// Group moves several parts as one.
type Group struct {
	Move   [2]float64  `json:"move"`
	Rotate float64     `json:"rotate"`
	Scale  float64     `json:"scale"`
	Pivot  *[2]float64 `json:"pivot"`
}

// Part is one shape.
type Part struct {
	ID      string      `json:"id"`
	Shape   string      `json:"shape"` // ellipse, box, polygon, blob, limb, line
	At      *[2]float64 `json:"at"`    // center of an ellipse or box
	Size    *[2]float64 `json:"size"`  // full width and height
	Points  [][]float64 `json:"points"`
	Round   float64     `json:"round"`
	Closed  bool        `json:"closed"` // of a line
	Fill    string      `json:"fill"`
	To      string      `json:"to"`     // bottom color of a gradient
	Stroke  float64     `json:"stroke"` // paint only a line this wide
	Shade   float64     `json:"shade"`  // 0 to 0.5: size of the shadow on the side away from the light
	Opacity *float64    `json:"opacity"`
	In      string      `json:"in"`     // stay inside this earlier part
	Mirror  *float64    `json:"mirror"` // also draw it mirrored about this x
	Rotate  float64     `json:"rotate"`
	Repeat  *Repeat     `json:"repeat"`
	Group   string      `json:"group"`
	Loose   bool        `json:"loose"` // meant to float, apart from the rest
}

// Repeat draws copies turned about a point.
type Repeat struct {
	Count  int        `json:"count"`
	Around [2]float64 `json:"around"`
}
