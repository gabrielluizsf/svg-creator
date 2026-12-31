package draw

import (
	"math"
	"testing"

	"github.com/gabrielluizsf/svg-creator/internal/geom"
)

func total(m Mask) float64 {
	sum := 0.0
	for _, v := range m.A {
		sum += float64(v)
	}
	return sum
}

func TestMaskAreaIsExact(t *testing.T) {
	for name, c := range map[string]struct {
		path geom.Path
		want float64
	}{
		"box":            {geom.Rect(geom.Pt{X: 20.3, Y: 20.7}, 15.5, 9.25, 0), 15.5 * 9.25},
		"circle":         {geom.Ellipse(geom.Pt{X: 32, Y: 32}, 40, 40), math.Pi * 400},
		"cut left":       {geom.Rect(geom.Pt{X: 0, Y: 30}, 20, 10, 0), 100},
		"cut right":      {geom.Rect(geom.Pt{X: 64, Y: 30}, 20, 10, 0), 100},
		"cut everywhere": {geom.Rect(geom.Pt{X: 32, Y: 32}, 900, 900, 0), 64 * 64},
		"outside":        {geom.Rect(geom.Pt{X: 200, Y: 30}, 20, 10, 0), 0},
	} {
		got := total(newMask(64, 64, [][]geom.Pt{c.path.Flatten(0.01)}))
		if math.Abs(got-c.want) > 0.01*c.want+0.05 {
			t.Errorf("%s: area %.2f, want %.2f", name, got, c.want)
		}
	}
}

// Many short pieces used to add up at the edge and make it jagged.
func TestStrokeEdgeDoesNotDependOnPieces(t *testing.T) {
	line := func(pieces int) Mask {
		m := Mask{64, 64, make([]float32, 64*64)}
		var pts []geom.Pt
		for i := range pieces + 1 {
			f := float64(i) / float64(pieces)
			pts = append(pts, geom.Pt{X: 10 + 40*f, Y: 12 + 30*f})
		}
		m.addStroke(pts, false, 6)
		return m
	}
	one, many := line(1), line(200)
	for i := range one.A {
		if math.Abs(float64(one.A[i]-many.A[i])) > 0.01 {
			t.Fatalf("pixel %d: %.3f with one piece, %.3f with many", i, one.A[i], many.A[i])
		}
	}
}

func TestLightenKeepsCreamFromTurningYellow(t *testing.T) {
	c, _ := ParseColor("#FBE9D3")
	if l := c.Lighten(0.06); int(l.R)-int(l.B) > int(c.R)-int(c.B) {
		t.Errorf("highlight %v is more yellow than %v", l, c)
	}
}

func TestParseColorRefusesMarkup(t *testing.T) {
	for _, s := range []string{"", "red", "#12", `#12345"`, "#+12345", "url(#x)", "#GGGGGG"} {
		if c, err := ParseColor(s); err == nil {
			t.Errorf("%q became %v", s, c)
		}
	}
}
