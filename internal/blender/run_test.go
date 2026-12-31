package blender

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeBlender puts a stand-in first in the PATH that writes down its arguments.
func fakeBlender(t *testing.T) (log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + log + "'\necho '{}' > \"$SVGM_OUT\"\n"
	if err := os.WriteFile(filepath.Join(dir, "blender"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	return log
}

func TestBlendFileNeverRunsItsScriptsNorBecomesAnOption(t *testing.T) {
	log := fakeBlender(t)
	t.Chdir(t.TempDir())
	const name = "--python-expr.blend"
	if err := os.WriteFile(name, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(name, "front", 64, 64); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(log)
	args := strings.Split(string(data), "\n")
	safe := false
	for _, a := range args {
		safe = safe || a == "--disable-autoexec"
		if a == name {
			t.Error("the file name reached Blender as an option")
		}
	}
	if !safe {
		t.Error("scripts inside the .blend may run")
	}
}

func TestOtherFilesAreRefused(t *testing.T) {
	fakeBlender(t)
	file := filepath.Join(t.TempDir(), "model.sh")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(file, "front", 64, 64); err == nil {
		t.Error("a .sh was accepted")
	}
}
