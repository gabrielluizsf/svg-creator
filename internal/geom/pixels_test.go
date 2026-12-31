package geom

import (
	"math"
	"testing"
)

// The rounded steps of a pixel border must not become many tiny curves.
func TestFitLoopIgnoresPixelNoise(t *testing.T) {
	var pts []Pt
	for i := range 3000 {
		s, c := math.Sincos(2 * math.Pi * float64(i) / 3000)
		p := Pt{math.Round((600+500*c)*2) / 2, math.Round((600+500*s)*2) / 2}
		if len(pts) == 0 || pts[len(pts)-1].Dist(p) > 0.4 {
			pts = append(pts, p)
		}
	}
	if n := len(FitLoop(pts, 0.9).Segs); n > 16 {
		t.Errorf("a circle takes %d curves", n)
	}
}
