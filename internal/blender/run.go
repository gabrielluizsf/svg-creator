// Package blender runs Blender without a window to get a model out of it.
package blender

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed svgm_model.py
var modelPy []byte

//go:embed start.py
var startPy []byte

//go:embed export.py
var exportPy []byte

// Views the camera can be placed at.
var Views = []string{"front", "back", "left", "right", "top", "three-quarter", "iso"}

const patience = 5 * time.Minute

// Export runs a model script (.py) or opens a saved scene (.blend), and
// returns its triangles as the camera sees them. Scripts inside a .blend are
// never run.
func Export(model, view string, w, h int) ([]byte, error) {
	model, err := filepath.Abs(model) // so that a name starting with - is no option
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(model); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "svgm-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	for name, data := range map[string][]byte{"svgm_model.py": modelPy, "start.py": startPy, "export.py": exportPy} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return nil, err
		}
	}
	args := []string{"--background", "--factory-startup", "--disable-autoexec", "--python-exit-code", "3"}
	switch strings.ToLower(filepath.Ext(model)) {
	case ".py":
		args = append(args, "--python", filepath.Join(dir, "start.py"), "--python", model)
	case ".blend":
		args = append(args, model)
	default:
		return nil, errors.New("the model must be a .py script or a .blend file")
	}
	args = append(args, "--python", filepath.Join(dir, "export.py"))
	out := filepath.Join(dir, "mesh.json")
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	cmd := exec.CommandContext(ctx, "blender", args...)
	cmd.Env = append(os.Environ(), "SVGM_LIB="+dir, "SVGM_OUT="+out, "SVGM_VIEW="+view, fmt.Sprintf("SVGM_SIZE=%dx%d", w, h))
	var log bytes.Buffer
	cmd.Stdout, cmd.Stderr = &log, &log
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("blender: %w\n%s", err, tail(log.String(), 15))
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, fmt.Errorf("blender wrote nothing\n%s", tail(log.String(), 15))
	}
	return data, nil
}

func tail(s string, lines int) string {
	all := strings.Split(strings.TrimSpace(s), "\n")
	return strings.Join(all[max(len(all)-lines, 0):], "\n")
}
