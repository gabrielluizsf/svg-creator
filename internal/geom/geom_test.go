package geom

import (
	"math"
	"testing"
)

func TestFitLoopStaysCloseWithFewCurves(t *testing.T) {
	var pts []Pt
	for i := range 600 {
		s, c := math.Sincos(2 * math.Pi * float64(i) / 600)
		pts = append(pts, Pt{200 + 150*c, 200 + 90*s})
	}
	p := FitLoop(pts, 0.9)
	if len(p.Segs) > 10 {
		t.Errorf("an ellipse took %d curves", len(p.Segs))
	}
	for _, q := range p.Flatten(0.1) {
		x, y := (q.X-200)/150, (q.Y-200)/90
		if off := math.Abs(math.Hypot(x, y)-1) * 90; off > 1.5 {
			t.Fatalf("%v is %.2f away from the ellipse", q, off)
		}
	}
}

func TestFitLoopKeepsCorners(t *testing.T) {
	var pts []Pt
	corners := []Pt{{10, 10}, {110, 10}, {110, 90}, {10, 90}}
	for i, a := range corners {
		for k := range 80 {
			pts = append(pts, Lerp(a, corners[(i+1)%4], float64(k)/80))
		}
	}
	p := FitLoop(pts, 0.9)
	if len(p.Segs) != 4 {
		t.Errorf("a box took %d segments", len(p.Segs))
	}
	for _, s := range p.Segs {
		if !s.Line {
			t.Error("a side of a box is not straight")
		}
	}
}

func TestLimbKeepsItsRadius(t *testing.T) {
	area := math.Abs(Area(Limb([]Joint{{Pt{0, 0}, 10}, {Pt{100, 0}, 10}}).Flatten(0.05)))
	if want := 2000 + math.Pi*100; math.Abs(area-want) > 0.03*want {
		t.Errorf("area %.0f, want %.0f", area, want)
	}
}

func TestReverseTwiceIsTheSame(t *testing.T) {
	p := Ellipse(Pt{5, 5}, 4, 8)
	q := p.Reverse()
	if Area(p.Flatten(0.1))*Area(q.Flatten(0.1)) >= 0 {
		t.Error("reversing did not change the direction")
	}
	r := q.Reverse()
	for i := range p.Segs {
		if p.Segs[i] != r.Segs[i] {
			t.Fatalf("segment %d changed", i)
		}
	}
}
