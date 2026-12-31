// Package mesh turns a 3D model seen by a camera into a flat drawing with few
// clean curves: it finds what is visible, splits it in tones of light, and
// draws an outline around each one.
package mesh

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/gabrielluizsf/svg-creator/internal/draw"
)

// Mesh is what the Blender script writes: triangles already projected.
type Mesh struct {
	Width   float64  `json:"width"`
	Height  float64  `json:"height"`
	Objects []Object `json:"objects"`
}

// Object is the triangles of one object that share a color. P has x, y and
// depth for each corner, N the normal, with z towards the viewer.
type Object struct {
	Name  string    `json:"name"`
	Color string    `json:"color"`
	P     []float64 `json:"p"`
	N     []float64 `json:"n"`

	fill draw.Color
}

const (
	maxObjects = 2000
	maxNumbers = 9 * 3_000_000
)

// Parse reads and checks a mesh.
func Parse(data []byte) (Mesh, error) {
	var m Mesh
	if err := json.Unmarshal(data, &m); err != nil {
		return m, err
	}
	if !(m.Width >= 1 && m.Width <= 4096 && m.Height >= 1 && m.Height <= 4096) || m.Width > 8*m.Height || m.Height > 8*m.Width {
		return m, fmt.Errorf("bad canvas %g x %g", m.Width, m.Height)
	}
	if len(m.Objects) == 0 {
		return m, fmt.Errorf("there is no object to draw")
	}
	if len(m.Objects) > maxObjects {
		return m, fmt.Errorf("over %d objects", maxObjects)
	}
	total := 0
	used := map[string]bool{}
	for i := range m.Objects {
		o := &m.Objects[i]
		if len(o.P) != len(o.N) || len(o.P)%9 != 0 {
			return m, fmt.Errorf("object %q: its points and normals do not match", o.Name)
		}
		if total += len(o.P); total > maxNumbers {
			return m, fmt.Errorf("over %d triangles: apply less subdivision", maxNumbers/9)
		}
		for _, v := range o.P {
			if math.Abs(v) > 1e7 {
				return m, fmt.Errorf("object %q: a point is out of range", o.Name)
			}
		}
		var err error
		if o.fill, err = draw.ParseColor(o.Color); err != nil {
			return m, fmt.Errorf("object %q: %w", o.Name, err)
		}
		id := cleanID(o.Name)
		for n := 2; used[id]; n++ {
			id = fmt.Sprintf("%s-%d", cleanID(o.Name), n)
		}
		used[id] = true
		o.Name = id
	}
	return m, nil
}

// cleanID makes a name safe to be an id inside the SVG.
func cleanID(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
		if b.Len() >= 40 {
			break
		}
	}
	id := strings.Trim(b.String(), "-")
	if id == "" || id[0] <= '9' {
		id = "o" + id
	}
	return id
}
