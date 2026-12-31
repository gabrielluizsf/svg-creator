package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gabrielluizsf/svg-creator/internal/scene"
)

// build draws a scene file.
func build(args []string) (problems int, err error) {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	out := flags.String("o", "", "the SVG to write")
	png := flags.String("png", "", "the preview to write")
	file, err := parseArgs(flags, args)
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	s, parts, err := scene.Parse(data)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", file, err)
	}
	d, err := scene.Build(s, parts)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", file, err)
	}
	loose := map[string]bool{}
	for _, p := range parts {
		loose[p.ID] = p.Loose
	}
	return finish(d, loose, file, *out, *png)
}
