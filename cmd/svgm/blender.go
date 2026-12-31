package main

import (
	"flag"
	"fmt"
	"slices"

	"github.com/gabrielluizsf/svg-creator/internal/blender"
	"github.com/gabrielluizsf/svg-creator/internal/draw"
	"github.com/gabrielluizsf/svg-creator/internal/mesh"
)

// fromBlender draws a 3D model.
func fromBlender(args []string) (problems int, err error) {
	flags := flag.NewFlagSet("blender", flag.ContinueOnError)
	out := flags.String("o", "", "the SVG to write")
	png := flags.String("png", "", "the preview to write")
	view := flags.String("view", "", "where to look from; default: the scene's camera, or three-quarter")
	size := flags.String("size", "512x512", "canvas")
	tones := flags.Int("tones", 3, "1 to 3 tones of light")
	line := flags.Float64("line", 0, "width of a line around each object")
	background := flags.String("background", "", "color behind")
	file, err := parseArgs(flags, args)
	if err != nil {
		return 0, err
	}
	var w, h int
	if n, _ := fmt.Sscanf(*size, "%dx%d", &w, &h); n != 2 || w < 16 || h < 16 || w > 4096 || h > 4096 {
		return 0, fmt.Errorf("size %q must be like 512x512", *size)
	}
	if *view != "" && !slices.Contains(blender.Views, *view) {
		return 0, fmt.Errorf("view must be one of %v", blender.Views)
	}
	if *tones < 1 || *tones > 3 || *line < 0 || *line > 100 {
		return 0, fmt.Errorf("tones goes from 1 to 3 and line from 0 to 100")
	}
	style := mesh.Style{Tones: *tones, Line: *line}
	if *background != "" {
		c, err := draw.ParseColor(*background)
		if err != nil {
			return 0, err
		}
		style.Background = &c
	}
	data, err := blender.Export(file, *view, w, h)
	if err != nil {
		return 0, err
	}
	m, err := mesh.Parse(data)
	if err != nil {
		return 0, err
	}
	d, err := m.Draw(style)
	if err != nil {
		return 0, err
	}
	return finish(d, nil, file, *out, *png)
}
