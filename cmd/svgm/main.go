// Command svgm models SVG drawings: from a list of parts, or from Blender.
package main

import (
	"fmt"
	"os"
)

const usage = `svgm models SVG drawings.

  svgm build scene.json   [-o out.svg] [-png preview.png]
      draws a scene made of parts, and checks it
  svgm blender model.py   [-o out.svg] [-png preview.png] [-view front]
                          [-size 512x512] [-tones 3] [-line 0] [-background "#RRGGBB"]
      draws a 3D model (.py script or .blend) as clean flat curves

Views: front back left right top three-quarter iso.
Exit code: 0 clean, 1 drawn but with problems to fix, 2 not drawn.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var problems int
	var err error
	switch os.Args[1] {
	case "build":
		problems, err = build(os.Args[2:])
	case "blender":
		problems, err = fromBlender(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		err = fmt.Errorf("unknown command %q\n\n%s", os.Args[1], usage)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "svgm:", err)
		os.Exit(2)
	}
	if problems > 0 {
		os.Exit(1)
	}
}
