//go:build !js

// Package desktopcli implements Linear project commands, including the explicit
// serve command for standalone Go WASM applications.
package desktopcli

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/23jdd/Linear/internal/desktopgen"
)

type Config struct {
	Name     string               `json:"name"`
	Native   string               `json:"native"`
	Frontend string               `json:"frontend"`
	Bindings string               `json:"bindings"`
	Assets   string               `json:"assets"`
	Static   string               `json:"static,omitempty"`
	Services []desktopgen.Service `json:"services"`
	WasmOpt  bool                 `json:"wasmOpt,omitempty"`
	Package  *PackageConfig       `json:"package,omitempty"`
}

const usage = `Usage: linear <command> [options]

Commands:
  init       Initialize a desktop project
  generate   Generate WASM service bindings
  dev        Build and watch a desktop project
  build      Build a desktop application
  package    Package a desktop application
  run        Run a built desktop application
  clean      Remove build outputs
  doctor     Check development tools and runtimes
  serve      Build and serve a standalone WASM application

Run linear <command> -h for command options.`

func IsCommand(s string) bool {
	switch s {
	case "init", "generate", "dev", "build", "package", "run", "clean", "doctor", "serve":
		return true
	}
	return false
}

func Run(args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return nil
	}
	command := args[0]
	if command == "help" || command == "-h" || command == "--help" {
		fmt.Println(usage)
		return nil
	}
	if !IsCommand(command) {
		return fmt.Errorf("linear: unknown command %q (run linear --help)", command)
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	if command == "serve" {
		addr := flags.String("addr", "127.0.0.1:8080", "HTTP listen address")
		flags.Usage = func() {
			fmt.Fprintln(flags.Output(), "Usage: linear serve [options] <wasm-package>")
			flags.PrintDefaults()
		}
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if flags.NArg() != 1 {
			return errors.New("usage: linear serve [options] <wasm-package>")
		}
		return serve(*addr, flags.Arg(0))
	}
	directory := flags.String("dir", ".", "desktop project directory")
	debug := flags.Bool("debug", false, "debug build (console subsystem, no stripping)")
	var release PackageConfig
	var noBuild bool
	if command == "package" {
		flags.StringVar(&release.Format, "format", "", "exe, zip, portable or msi (default zip)")
		flags.StringVar(&release.Backend, "backend", "", "webview2, chrome or cef")
		flags.StringVar(&release.Version, "version", "", "release version (major.minor.patch)")
		flags.StringVar(&release.Publisher, "publisher", "", "application publisher")
		flags.StringVar(&release.ID, "id", "", "stable application ID")
		flags.StringVar(&release.Icon, "icon", "", "Windows .ico file")
		flags.StringVar(&release.CEFDir, "cef-dir", "", "assembled CEF runtime directory")
		flags.BoolVar(&noBuild, "no-build", false, "package the existing dist executable")
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if command == "doctor" {
		return doctor()
	}
	if command == "init" {
		if flags.NArg() > 1 {
			return errors.New("usage: linear init [directory]")
		}
		if flags.NArg() == 1 {
			*directory = flags.Arg(0)
		}
		return initProject(*directory)
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %s", flags.Arg(0))
	}
	root, err := filepath.Abs(*directory)
	if err != nil {
		return err
	}
	cfg, err := load(root)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	switch command {
	case "generate":
		return desktopgen.Generate(root, cfg.Services, cfg.Bindings)
	case "build":
		_, err := build(ctx, root, cfg, *debug)
		return err
	case "package":
		p, err := resolvePackage(cfg, release)
		if err != nil {
			return err
		}
		return packageApp(ctx, root, cfg, p, *debug, noBuild)
	case "dev":
		return dev(ctx, root, cfg)
	case "run":
		cmd := exec.CommandContext(ctx, exePath(root, cfg))
		cmd.Dir = root
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	case "clean": // Only task-owned directories/known generated assets, never source files.
		if err := os.RemoveAll(filepath.Join(root, ".linear")); err != nil {
			return err
		}
		if err := os.Remove(exePath(root, cfg)); err != nil && !os.IsNotExist(err) {
			return err
		}
		for _, name := range []string{"app.wasm", "app.wasm.gz", "wasm_exec.js"} {
			if err := os.Remove(filepath.Join(root, cfg.Assets, name)); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("unknown desktop command %s", command)
}

func load(root string) (Config, error) {
	c := Config{Name: "app", Native: ".", Frontend: "./frontend", Bindings: "frontend/bindings/bindings_gen.go", Assets: "assets"}
	data, err := os.ReadFile(filepath.Join(root, "linear.json"))
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	if c.Name == "" || filepath.Base(c.Name) != c.Name || strings.ContainsAny(c.Name, "/\\:") || c.Name == "." || c.Name == ".." {
		return c, errors.New("invalid application name")
	}
	for _, p := range []string{c.Native, c.Frontend, c.Bindings, c.Assets, c.Static} {
		if p == "" {
			continue
		}
		if filepath.IsAbs(p) || filepath.Clean(p) == ".." || strings.HasPrefix(filepath.Clean(p), ".."+string(filepath.Separator)) {
			return c, fmt.Errorf("path must be inside project: %s", p)
		}
	}
	if c.Assets == "" || c.Bindings == "" || c.Frontend == "" || c.Native == "" {
		return c, errors.New("missing project paths")
	}
	if filepath.Clean(c.Assets) == "." || filepath.Ext(c.Bindings) != ".go" || (c.Static != "" && (filepath.Clean(c.Static) == "." || under(filepath.Join(root, c.Static), filepath.Join(root, c.Assets)) || under(filepath.Join(root, c.Assets), filepath.Join(root, c.Static)))) {
		return c, errors.New("assets, static and generated bindings must be separate project paths")
	}
	return c, nil
}
func exePath(root string, c Config) string {
	name := c.Name
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(root, "dist", name)
}

func goCommand(ctx context.Context, root, goos, goarch string, args ...string) error {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func makeStage(root string) (string, error) {
	parent := filepath.Join(root, ".linear")
	if err := os.MkdirAll(parent, 0755); err != nil {
		return "", err
	}
	return os.MkdirTemp(parent, "stage-")
}

func wasm(ctx context.Context, root string, c Config, stage string, debug bool) error {
	flags := []string{"build", "-trimpath", "-o", filepath.Join(stage, "app.wasm")}
	if !debug {
		flags = append(flags, "-ldflags=-s -w")
	}
	flags = append(flags, c.Frontend)
	fmt.Println("Building Linear WASM...")
	if err := goCommand(ctx, root, "js", "wasm", flags...); err != nil {
		return err
	}
	if c.WasmOpt && !debug {
		tool, err := exec.LookPath("wasm-opt")
		if err != nil {
			return fmt.Errorf("wasmOpt enabled but wasm-opt missing: %w", err)
		}
		target := filepath.Join(stage, "app.wasm")
		cmd := exec.CommandContext(ctx, tool, "-Oz", target, "-o", target+".opt")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
		if err := os.Rename(target+".opt", target); err != nil {
			return err
		}
	}
	cmd := exec.CommandContext(ctx, "go", "env", "GOROOT")
	cmd.Dir = root
	raw, err := cmd.Output()
	if err != nil {
		return err
	}
	goroot := strings.TrimSpace(string(raw))
	loader := filepath.Join(goroot, "lib", "wasm", "wasm_exec.js")
	if _, err := os.Stat(loader); err != nil {
		loader = filepath.Join(goroot, "misc", "wasm", "wasm_exec.js")
	}
	data, err := os.ReadFile(loader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "wasm_exec.js"), data, 0644); err != nil {
		return err
	}
	if c.Static != "" {
		if err := copyStatic(filepath.Join(root, c.Static), stage); err != nil {
			return err
		}
	}
	if !debug {
		in, err := os.Open(filepath.Join(stage, "app.wasm"))
		if err != nil {
			return err
		}
		out, err := os.Create(filepath.Join(stage, "app.wasm.gz"))
		if err != nil {
			in.Close()
			return err
		}
		gz, _ := gzip.NewWriterLevel(out, gzip.BestCompression)
		_, err = io.Copy(gz, in)
		e1, e2 := gz.Close(), out.Close()
		in.Close()
		if err != nil {
			return err
		}
		if e1 != nil {
			return e1
		}
		if e2 != nil {
			return e2
		}
		if err := os.Remove(filepath.Join(stage, "app.wasm")); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(stage, "revision"), []byte(fmt.Sprint(time.Now().UnixNano())), 0644)
}

func copyStatic(source, dest string) error {
	return filepath.WalkDir(source, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("static symlink unsupported: %s", p)
		}
		rel, err := filepath.Rel(source, p)
		if err != nil {
			return err
		}
		if !isStatic(rel) || strings.HasPrefix(filepath.Base(rel), ".") {
			return fmt.Errorf("reserved asset filename %s", rel)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
}

func publish(stage, dest string) error { return publishMode(stage, dest, true) }

const staticManifest = ".linear-static.json"

func isStatic(name string) bool {
	return name != "app.wasm" && name != "app.wasm.gz" && name != "wasm_exec.js" && name != "revision" && name != staticManifest
}

func publishMode(stage, dest string, includeWASM bool) error {
	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}
	var prior []string
	if data, err := os.ReadFile(filepath.Join(dest, staticManifest)); err == nil {
		if err := json.Unmarshal(data, &prior); err != nil {
			return fmt.Errorf("invalid static manifest: %w", err)
		}
	}
	current := make(map[string]bool)
	err := filepath.WalkDir(stage, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(stage, p)
		if err != nil {
			return err
		}
		if rel == "revision" {
			return nil
		}
		if isStatic(rel) {
			current[rel] = true
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		return atomicWrite(target, data)
	})
	if err != nil {
		return err
	}
	for _, name := range prior {
		if current[name] {
			continue
		}
		if !isStatic(name) || filepath.IsAbs(name) || !under(filepath.Join(dest, name), dest) || filepath.Clean(name) == "." {
			return fmt.Errorf("invalid static manifest path: %q", name)
		}
		if err := os.Remove(filepath.Join(dest, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	paths := make([]string, 0, len(current))
	for name := range current {
		paths = append(paths, name)
	}
	slices.Sort(paths)
	manifest, _ := json.Marshal(paths)
	if err := atomicWrite(filepath.Join(dest, staticManifest), manifest); err != nil {
		return err
	}
	if includeWASM {
		for _, name := range []string{"app.wasm", "app.wasm.gz"} {
			if _, err := os.Stat(filepath.Join(stage, name)); os.IsNotExist(err) {
				if err := os.Remove(filepath.Join(dest, name)); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
		}
	}
	rev, err := os.ReadFile(filepath.Join(stage, "revision"))
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(dest, "revision"), rev)
}

func refreshStatic(root string, c Config, dest string) error {
	stage, err := makeStage(root)
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if c.Static != "" {
		if err := copyStatic(filepath.Join(root, c.Static), stage); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(stage, "revision"), []byte(fmt.Sprint(time.Now().UnixNano())), 0644); err != nil {
		return err
	}
	return publishMode(stage, dest, false)
}
func atomicWrite(target string, data []byte) error {
	if old, err := os.ReadFile(target); err == nil && bytes.Equal(old, data) {
		return nil
	}
	f, err := os.CreateTemp(filepath.Dir(target), ".linear-write-")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(name, target)
}

func native(ctx context.Context, root string, c Config, target string, debug bool) error {
	args := []string{"build", "-trimpath", "-o", target}
	if !debug {
		ld := "-s -w"
		if runtime.GOOS == "windows" {
			ld += " -H windowsgui"
		}
		args = append(args, "-ldflags="+ld)
	} else {
		args = append(args, "-ldflags=-X github.com/23jdd/Linear/desktop.buildDebug=1")
	}
	args = append(args, c.Native)
	fmt.Println("Building Native...")
	return goCommand(ctx, root, runtime.GOOS, runtime.GOARCH, args...)
}

func build(ctx context.Context, root string, c Config, debug bool) (string, error) {
	if err := desktopgen.Generate(root, c.Services, c.Bindings); err != nil {
		return "", err
	}
	stage, err := makeStage(root)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	if err := wasm(ctx, root, c, stage, debug); err != nil {
		return "", err
	}
	if err := publish(stage, filepath.Join(root, c.Assets)); err != nil {
		return "", err
	}
	target := exePath(root, c)
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return "", err
	}
	temp := filepath.Join(stage, filepath.Base(target))
	if err := native(ctx, root, c, temp, debug); err != nil {
		return "", err
	}
	if err := replaceExecutable(temp, target); err != nil {
		return "", err
	}
	fmt.Println("Built:", target)
	return target, nil
}

// The destination may be temporarily locked by Windows or a virus scanner.
// Build into a separate file first; never truncate the last known-good binary.
func replaceExecutable(source, target string) error {
	var err error
	for i := 0; i < 6; i++ {
		if err = os.Rename(source, target); err == nil {
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	if _, statErr := os.Stat(target); statErr != nil {
		return err
	}
	backup := target + fmt.Sprintf(".previous-%d", time.Now().UnixNano())
	if moveErr := os.Rename(target, backup); moveErr != nil {
		return fmt.Errorf("cannot replace %s (close the existing app and retry): %w", target, err)
	}
	if err = os.Rename(source, target); err != nil {
		if restoreErr := os.Rename(backup, target); restoreErr != nil {
			return fmt.Errorf("publish failed: %v; previous binary preserved at %s: %w", err, backup, restoreErr)
		}
		return err
	}
	if removeErr := os.Remove(backup); removeErr != nil {
		fmt.Fprintln(os.Stderr, "previous binary retained:", backup)
	}
	return nil
}

func doctor() error {
	cmd := exec.Command("go", "version")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	if p, e := exec.LookPath("wasm-opt"); e == nil {
		fmt.Println("wasm-opt:", p)
	} else {
		fmt.Println("wasm-opt: optional, not found")
	}
	if p, e := exec.LookPath("wix"); e == nil {
		fmt.Println("WiX Toolset:", p)
	} else {
		fmt.Println("WiX Toolset: optional (MSI packaging), not found")
	}
	return checkWindowRuntime()
}
