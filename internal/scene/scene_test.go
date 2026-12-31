package scene

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/gabrielluizsf/svg-creator/internal/check"
	"github.com/gabrielluizsf/svg-creator/internal/draw"
)

func make1(t *testing.T, parts string) (draw.Drawing, error) {
	t.Helper()
	s, p, err := Parse([]byte(`{"size":[100,100],"palette":{"a":"#E8743B"},"parts":[` + parts + `]}`))
	if err != nil {
		return draw.Drawing{}, err
	}
	return Build(s, p)
}

func TestMistakesAreExplained(t *testing.T) {
	for parts, want := range map[string]string{
		`{"id":"x","shape":"ellipse","at":[1,1],"size":[5,5],"fil":"a"}`:                                           "unknown field",
		`{"id":"x","shape":"line","points":[[1,1],[9,9]],"stroke":"ink","fill":"a"}`:                               "\"stroke\" cannot be a string here: it must be a number",
		`{"id":"x","shape":"star","fill":"a"}`:                                                                     "does not exist",
		`{"id":"x","shape":"ellipse","fill":"a"}`:                                                                  "needs",
		`{"id":"x","shape":"ellipse","at":[1,1],"size":[5,5],"fill":"b"}`:                                          "not in the palette",
		`{"id":"x","shape":"ellipse","at":[1,1],"size":[5,5],"fill":"a","in":"y"}`:                                 "comes before",
		`{"id":"x","shape":"limb","points":[[1,1],[2,2]],"fill":"a"}`:                                              "radius",
		`{"id":"x\"><script>","shape":"ellipse","at":[1,1],"size":[5,5],"fill":"a"}`:                               "lowercase",
		`{"id":"x","shape":"ellipse","at":[1,1],"size":[5,5],"fill":"#1\"/><a"}`:                                   "not a color",
		`{"id":"x","shape":"ellipse","at":[1e9,1],"size":[5,5],"fill":"a"}`:                                        "out of range",
		`{"id":"x","shape":"blob","points":[[1],[2,2],[3,3]],"fill":"a"}`:                                          "a point is",
		`{"id":"x","shape":"ellipse","at":[1,1],"size":[5,5],"fill":"a","repeat":{"count":999999,"around":[0,0]}}`: "repeat count",
	} {
		if _, err := make1(t, parts); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n got %v, want %q", parts, err, want)
		}
	}
}

func problems(t *testing.T, parts string) string {
	t.Helper()
	d, err := make1(t, parts)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(check.Report(d, check.Options{}).Problems, "\n")
}

func TestCheckFindsWhatLooksWrong(t *testing.T) {
	body := `{"id":"body","shape":"ellipse","at":[50,50],"size":[84,84],"fill":"a"}`
	for name, c := range map[string]struct{ parts, want string }{
		"floating":  {`{"id":"body","shape":"box","at":[30,50],"size":[50,84],"fill":"a"},{"id":"ear","shape":"box","at":[85,50],"size":[20,20],"fill":"#222222"}`, "ear: floats"},
		"cut":       {body + `,{"id":"leg","shape":"box","at":[95,50],"size":[30,10],"fill":"#222222"}`, "leg: goes"},
		"covered":   {`{"id":"eye","shape":"box","at":[50,50],"size":[10,10],"fill":"#222222"},` + body, "eye: almost all"},
		"melts":     {body + `,{"id":"arm","shape":"box","at":[50,50],"size":[20,30],"fill":"#E9753D"}`, "arm: melts"},
		"small":     {`{"id":"dot","shape":"box","at":[50,50],"size":[20,20],"fill":"a"}`, "small"},
		"misplaced": {body + `,{"id":"spot","shape":"box","at":[4,4],"size":[6,6],"fill":"#222222","in":"body"}`, "nothing of it is inside body"},
	} {
		if got := problems(t, c.parts); !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
	if got := problems(t, body); got != "" {
		t.Errorf("a good drawing got: %s", got)
	}
}

// The lit side of a shaded part is painted once: no dark fringe on it.
func TestShadeLeavesTheLitEdgeClean(t *testing.T) {
	with, err := make1(t, `{"id":"x","shape":"ellipse","at":[50,50],"size":[80,80],"fill":"a","shade":0.1}`)
	if err != nil {
		t.Fatal(err)
	}
	flat, _ := make1(t, `{"id":"x","shape":"ellipse","at":[50,50],"size":[80,80],"fill":"a"}`)
	white := draw.Color{R: 255, G: 255, B: 255}
	a, b := with.Render(200, white), flat.Render(200, white)
	for y := range 100 {
		for x := range 80 {
			if a.NRGBAAt(x, y) != b.NRGBAAt(x, y) {
				t.Fatalf("pixel %d,%d is %v, want %v", x, y, a.NRGBAAt(x, y), b.NRGBAAt(x, y))
			}
		}
	}
	if a.NRGBAAt(150, 150) == b.NRGBAAt(150, 150) {
		t.Error("there is no shadow")
	}
}

func TestOpenBeakIsNoted(t *testing.T) {
	d, err := make1(t, `{"id":"top","shape":"limb","points":[[10,50,4],[50,40,4],[90,50,4]],"fill":"a"},{"id":"bottom","shape":"limb","points":[[10,50,4],[50,60,4],[90,50,4]],"fill":"a"}`)
	if err != nil {
		t.Fatal(err)
	}
	if n := check.Report(d, check.Options{}).Notes; len(n) != 1 || !strings.Contains(n[0], "top, bottom") {
		t.Errorf("notes: %q", n)
	}
}

func TestExamplesAreCleanAndSafe(t *testing.T) {
	for _, name := range []string{"fox", "bird"} {
		t.Run(name, func(t *testing.T) { cleanAndSafe(t, "../../examples/"+name+".json") })
	}
}

func cleanAndSafe(t *testing.T, file string) {
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	s, parts, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	d, err := Build(s, parts)
	if err != nil {
		t.Fatal(err)
	}
	if r := check.Report(d, check.Options{}); len(r.Problems) > 0 {
		t.Errorf("problems: %v", r.Problems)
	}
	dec := xml.NewDecoder(strings.NewReader(string(d.SVG())))
	allowed := map[string]bool{"svg": true, "defs": true, "g": true, "path": true, "rect": true, "clipPath": true, "linearGradient": true, "stop": true}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if e, ok := tok.(xml.StartElement); ok && !allowed[e.Name.Local] {
			t.Errorf("unexpected element %s", e.Name.Local)
		}
	}
}

// Every layer's mask used to be kept: a long list of parts took gigabytes.
func TestManyPartsUseLittleMemory(t *testing.T) {
	var parts []string
	for i := range 300 {
		parts = append(parts, fmt.Sprintf(`{"id":"p%d","shape":"ellipse","at":[50,50],"size":[80,80],"fill":"a"}`, i))
	}
	d, err := make1(t, strings.Join(parts, ","))
	if err != nil {
		t.Fatal(err)
	}
	peak := uint64(0)
	d.EachMask(640, func(i int, _ draw.Mask) {
		if i%50 == 49 {
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			peak = max(peak, m.HeapAlloc)
		}
	})
	if peak > 60<<20 {
		t.Errorf("%d MB in use", peak>>20)
	}
}

func BenchmarkBuildAndCheck(b *testing.B) {
	data, err := os.ReadFile("../../examples/fox.json")
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		s, parts, _ := Parse(data)
		d, _ := Build(s, parts)
		check.Report(d, check.Options{})
	}
}
