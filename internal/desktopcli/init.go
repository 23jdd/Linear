//go:build !js

package desktopcli

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"text/template"

	"github.com/23jdd/Linear/internal/desktopgen"
)

//go:embed templates/starter
var starterTemplates embed.FS

func starterFiles(module, name string) (map[string]string, error) {
	files := make(map[string]string)
	for _, path := range []string{"main.go", "services/starter.go", "frontend/main.go", "README.md"} {
		src, err := starterTemplates.ReadFile("templates/starter/" + path + ".tmpl")
		if err != nil {
			return nil, err
		}
		tmpl, err := template.New(path).Parse(string(src))
		if err != nil {
			return nil, err
		}
		var out bytes.Buffer
		if err = tmpl.Execute(&out, struct{ Module, Name string }{module, name}); err != nil {
			return nil, err
		}
		files[path] = out.String()
	}
	logo, err := starterTemplates.ReadFile("templates/starter/frontend/logo.svg")
	if err != nil {
		return nil, err
	}
	files["frontend/logo.svg"] = string(logo)
	return files, nil
}

func initProject(directory string) error {
	root, err := filepath.Abs(directory)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("linear init requires an empty directory")
	}
	name := filepath.Base(root)
	if strings.ContainsAny(name, " /\\:") {
		return fmt.Errorf("choose a directory with a Go module-compatible name")
	}
	module := "example.com/" + name
	cfg := Config{Name: name, Native: ".", Frontend: "./frontend", Bindings: "frontend/bindings/bindings_gen.go", Assets: "assets", Services: []desktopgen.Service{{Package: "./services", Type: "StarterService"}}, Package: &PackageConfig{Format: "zip", Version: "0.1.0", Publisher: name}}
	config, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	files, err := starterFiles(module, name)
	if err != nil {
		return err
	}
	files["linear.json"] = string(config) + "\n"
	files["assets/keep.txt"] = "Linear build prepares the WASM assets here.\n"
	files[".gitignore"] = ".linear/\ndist/\nassets/app.wasm*\nassets/wasm_exec.js\nassets/revision\nassets/.linear-static.json\n"
	mod := "module " + module + "\n\ngo 1.27\n"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Path == "github.com/23jdd/Linear" && info.Main.Version != "(devel)" && info.Main.Version != "" {
		mod += "\nrequire github.com/23jdd/Linear " + info.Main.Version + "\n"
	}
	files["go.mod"] = mod
	for path, data := range files {
		if filepath.Ext(path) == ".go" {
			formatted, err := format.Source([]byte(data))
			if err != nil {
				return err
			}
			data = string(formatted)
		}
		target := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(data), 0644); err != nil {
			return err
		}
	}
	printSuccess("Created %s", root)
	printHint("If needed: go get github.com/23jdd/Linear; then linear generate; go mod tidy; linear dev")
	return nil
}
