//go:build !js

package desktopcli

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitStarterProject(t *testing.T) {
	root := filepath.Join(t.TempDir(), "hello-linear")
	if err := initProject(root); err != nil {
		t.Fatal(err)
	}
	cfg, err := load(root)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "hello-linear" || len(cfg.Services) != 1 || cfg.Services[0].Type != "StarterService" || cfg.Services[0].Package != "./services" {
		t.Fatalf("unexpected starter config: %+v", cfg)
	}
	for path, expected := range map[string]string{
		"main.go":             "app.RegisterService(&services.StarterService{})",
		"services/starter.go": "runtime.GOOS",
		"frontend/main.go":    "bindings.StarterService.Greet(value)",
		"frontend/logo.svg":   "Linear UI",
		"README.md":           "linear dev",
		"go.mod":              "module example.com/hello-linear",
	} {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || !strings.Contains(string(data), expected) {
			t.Fatalf("%s missing %q: %v", path, expected, err)
		}
	}
	if err := initProject(root); err == nil {
		t.Fatal("init must not overwrite an existing project")
	}
}

// Keep the runnable starter example aligned with the code emitted by init.
func TestStarterExampleMatchesTemplate(t *testing.T) {
	root := filepath.Join("..", "..", "desktop", "examples", "starter")
	files, err := starterFiles("github.com/23jdd/Linear/desktop/examples/starter", "linear-starter")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"main.go", "services/starter.go", "frontend/main.go", "frontend/logo.svg"} {
		got, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		want := []byte(files[path])
		if filepath.Ext(path) == ".go" {
			want, err = format.Source(want)
			if err != nil {
				t.Fatal(err)
			}
		}
		// Checkout line endings may differ on Windows.
		normalize := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
		if !bytes.Equal(normalize(got), normalize(want)) {
			t.Errorf("starter example %s is out of sync with its init template", path)
		}
	}
}
