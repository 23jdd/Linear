//go:build !js

package desktopcli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunExplicitCommands(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}, {"serve", "-h"}, {"package", "-h"}} {
		if err := Run(args); err != nil {
			t.Errorf("Run(%v): %v", args, err)
		}
	}
	for _, args := range [][]string{{"./examples/showcase"}, {"-addr", "127.0.0.1:8080"}} {
		if err := Run(args); err == nil || !strings.Contains(err.Error(), "unknown command") {
			t.Errorf("Run(%v) = %v, want unknown command", args, err)
		}
	}
	for _, args := range [][]string{{"serve"}, {"serve", "./one", "./two"}} {
		if err := Run(args); err == nil || !strings.Contains(err.Error(), "usage: linear serve") {
			t.Errorf("Run(%v) = %v, want serve usage error", args, err)
		}
	}
}

func TestStaticReloadPreservesWASM(t *testing.T) {
	root := t.TempDir()
	stage := filepath.Join(root, "stage")
	dest := filepath.Join(root, "assets")
	static := filepath.Join(root, "static")
	for _, dir := range []string{stage, dest, static} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range map[string]string{"app.wasm": "wasm", "wasm_exec.js": "loader", "revision": "1", "old.txt": "old"} {
		if err := os.WriteFile(filepath.Join(stage, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := publish(stage, dest); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(static, "new.txt"), []byte("updated"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := refreshStatic(root, Config{Static: "static"}, dest); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"app.wasm": "wasm", "wasm_exec.js": "loader", "new.txt": "updated"} {
		got, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s: %s %v", name, got, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "old.txt")); !os.IsNotExist(err) {
		t.Fatal("old static resource retained")
	}
	if revision, _ := os.ReadFile(filepath.Join(dest, "revision")); string(revision) == "1" {
		t.Fatal("reload revision unchanged")
	}
}
