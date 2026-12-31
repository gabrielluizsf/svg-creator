package main

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabrielluizsf/svg-creator/internal/check"
	"github.com/gabrielluizsf/svg-creator/internal/draw"
)

// finish writes the files and tells how the drawing came out.
func finish(d draw.Drawing, loose map[string]bool, in, out, preview string) (int, error) {
	if out == "" {
		out = strings.TrimSuffix(in, filepath.Ext(in)) + ".svg"
	}
	if filepath.Ext(out) != ".svg" || (preview != "" && filepath.Ext(preview) != ".png") {
		return 0, errors.New("-o must end in .svg and -png in .png")
	}
	svg := d.SVG()
	if err := os.WriteFile(out, svg, 0o644); err != nil {
		return 0, err
	}
	if preview != "" {
		var b bytes.Buffer
		if err := png.Encode(&b, d.Sheet()); err != nil {
			return 0, err
		}
		if err := os.WriteFile(preview, b.Bytes(), 0o644); err != nil {
			return 0, err
		}
	}
	r := check.Report(d, check.Options{Loose: loose})
	fmt.Printf("wrote %s (%.1f KB)\n\nparts, in canvas units:\n%s\nwhat is seen where:\n%s\n", out, float64(len(svg))/1024, check.Boxes(d), r.Picture)
	for _, n := range r.Notes {
		fmt.Println("look at this:", n)
	}
	if len(r.Problems) == 0 {
		fmt.Println("no problems found")
		return 0, nil
	}
	fmt.Printf("%d problems:\n", len(r.Problems))
	for _, p := range r.Problems {
		fmt.Println("  -", p)
	}
	return len(r.Problems), nil
}
