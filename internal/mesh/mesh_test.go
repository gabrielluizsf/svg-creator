package mesh

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/gabrielluizsf/svg-creator/internal/draw"
)

// ball is a sphere as Blender would send it.
func ball(name, color string, cx, cy, depth, r float64) Object {
	o := Object{Name: name, Color: color}
	at := func(i, j int) [3]float64 {
		a, b := math.Pi*float64(i)/40, 2*math.Pi*float64(j)/80
		return [3]float64{math.Sin(a) * math.Cos(b), math.Cos(a), math.Sin(a) * math.Sin(b)}
	}
	add := func(n [3]float64) {
		o.P = append(o.P, cx+r*n[0], cy-r*n[1], depth-r*n[2])
		o.N = append(o.N, n[:]...)
	}
	for i := range 40 {
		for j := range 80 {
			for _, n := range [][3]float64{at(i, j), at(i+1, j), at(i+1, j+1), at(i, j), at(i+1, j+1), at(i, j+1)} {
				add(n)
			}
		}
	}
	return o
}

func scene(t testing.TB, objects ...Object) Mesh {
	t.Helper()
	var b strings.Builder
	for i, o := range objects {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"name":%q,"color":%q,"p":%s,"n":%s}`, o.Name, o.Color, list(o.P), list(o.N))
	}
	m, err := Parse([]byte(`{"width":512,"height":512,"objects":[` + b.String() + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func list(v []float64) string { return strings.ReplaceAll(fmt.Sprint(v), " ", ",") }

func TestNearObjectHidesFarOne(t *testing.T) {
	m := scene(t, ball("near", "#3050E0", 256, 256, 100, 100), ball("far", "#E8743B", 330, 256, 900, 120))
	d, err := m.Draw(Style{Tones: 1})
	if err != nil {
		t.Fatal(err)
	}
	img := d.Render(512, draw.Color{R: 255, G: 255, B: 255})
	for name, c := range map[string]struct {
		x, y int
		want string
	}{"near": {300, 256, "#3050E0"}, "far": {420, 256, "#E8743B"}, "nothing": {20, 20, "#FFFFFF"}} {
		p := img.NRGBAAt(c.x, c.y)
		if got := (draw.Color{R: p.R, G: p.G, B: p.B}).String(); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

func TestBallIsRoundLitAndSmall(t *testing.T) {
	d, err := scene(t, ball("Ball.001", "#E8743B", 256, 256, 500, 200)).Draw(Style{Tones: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Layers) != 3 {
		t.Fatalf("%d layers, want base, shadow and highlight", len(d.Layers))
	}
	for _, p := range d.Layers[0].Paths[0].Flatten(0.2) {
		if off := math.Abs(math.Hypot(p.X-256, p.Y-256) - 200); off > 1.2 {
			t.Fatalf("the outline is off by %.2f at %v", off, p)
		}
	}
	// Reading directions from too few pixels once took 52 curves for this.
	if n := len(d.Layers[0].Paths[0].Segs); n > 16 {
		t.Errorf("a circle takes %d curves", n)
	}
	if d.Layers[0].Part != "ball-001" {
		t.Errorf("id %q", d.Layers[0].Part)
	}
}

func TestParseRefusesBadMeshes(t *testing.T) {
	for _, s := range []string{
		`{`, `{"width":512,"height":512,"objects":[]}`,
		`{"width":1e9,"height":512,"objects":[{"name":"a","color":"#FFFFFF"}]}`,
		`{"width":512,"height":512,"objects":[{"name":"a","color":"#FFFFFF","p":[1,2],"n":[1,2]}]}`,
		`{"width":512,"height":512,"objects":[{"name":"a","color":"x","p":[],"n":[]}]}`,
	} {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("%s was accepted", s)
		}
	}
}

func TestCleanID(t *testing.T) {
	for in, want := range map[string]string{"Ear.L": "ear-l", `"><script>`: "script", "": "o", "3d": "o3d", "çã": "o"} {
		if got := cleanID(in); got != want {
			t.Errorf("%q became %q, want %q", in, got, want)
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	m := scene(b, ball("a", "#3050E0", 256, 256, 100, 100), ball("b", "#E8743B", 330, 256, 900, 120))
	for b.Loop() {
		if _, err := m.Draw(Style{Tones: 3}); err != nil {
			b.Fatal(err)
		}
	}
}
