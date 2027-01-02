//go:build !js

package desktopcli

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/23jdd/Linear/internal/desktopgen"
	"github.com/fsnotify/fsnotify"
)

type child struct {
	cmd  *exec.Cmd
	done chan error
	dir  string
}

func launch(ctx context.Context, root, target, assets, dir string) (*child, error) {
	cmd := exec.CommandContext(ctx, target)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "LINEAR_DEV_ASSETS="+assets)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &child{cmd: cmd, done: make(chan error, 1), dir: dir}
	go func() { p.done <- cmd.Wait() }()
	return p, nil
}
func (p *child) stop() {
	if p == nil {
		return
	}
	_ = p.cmd.Process.Kill()
	<-p.done
	_ = os.RemoveAll(p.dir)
}

func under(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
func ignored(root string, c Config, path string) bool {
	for _, name := range []string{".git", ".idea", ".linear", "dist", c.Assets} {
		if name != "" && under(path, filepath.Join(root, name)) {
			return true
		}
	}
	return filepath.Clean(path) == filepath.Join(root, c.Bindings) || strings.HasSuffix(path, "~") || strings.HasSuffix(path, ".tmp")
}
func watchTree(w *fsnotify.Watcher, root string, c Config, dir string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			return nil
		}
		if ignored(root, c, p) {
			return filepath.SkipDir
		}
		return w.Add(p)
	})
}

// dev serializes builds and coalesces writes. The running app is replaced only
// after a successful build, and WASM-only edits keep the native process alive.
func dev(ctx context.Context, root string, c Config) error {
	assets := filepath.Join(root, ".linear", "devassets")
	if err := os.MkdirAll(assets, 0755); err != nil {
		return err
	}
	var running *child
	defer func() {
		if running != nil {
			running.stop()
		}
	}()
	rebuild := func(full bool) error {
		if full {
			if err := desktopgen.Generate(root, c.Services, c.Bindings); err != nil {
				return err
			}
		}
		stage, err := makeStage(root)
		if err != nil {
			return err
		}
		defer os.RemoveAll(stage)
		if err := wasm(ctx, root, c, stage, true); err != nil {
			return err
		}
		if !full {
			return publish(stage, assets)
		}
		bin, err := makeStage(root)
		if err != nil {
			return err
		}
		name := "app"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		target := filepath.Join(bin, name)
		if err := native(ctx, root, c, target, true); err != nil {
			_ = os.RemoveAll(bin)
			return err
		}
		if err := publish(stage, assets); err != nil {
			_ = os.RemoveAll(bin)
			return err
		}
		if running != nil {
			running.stop()
			running = nil
		}
		next, err := launch(ctx, root, target, assets, bin)
		if err != nil {
			_ = os.RemoveAll(bin)
			return err
		}
		running = next
		return nil
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	if err := watchTree(watcher, root, c, root); err != nil {
		return err
	}
	if err := rebuild(true); err != nil {
		return err
	}
	fmt.Println("Linear dev: watching", root)
	var timer *time.Timer
	var tick <-chan time.Time
	full, pending, wasmChanged := false, false, false
	for {
		var done <-chan error
		if running != nil {
			done = running.done
		}
		select {
		case <-ctx.Done():
			return nil
		case err := <-done:
			_ = os.RemoveAll(running.dir)
			running = nil
			return err
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			fmt.Fprintln(os.Stderr, "watch:", err)
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if ignored(root, c, event.Name) {
				continue
			}
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					_ = watchTree(watcher, root, c, event.Name)
				}
			}
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			ext := filepath.Ext(event.Name)
			static := c.Static != "" && under(event.Name, filepath.Join(root, c.Static))
			if !static && ext != ".go" && filepath.Base(event.Name) != "go.mod" && filepath.Base(event.Name) != "go.sum" && filepath.Base(event.Name) != "linear.json" {
				continue
			}
			pending = true
			if !static {
				wasmChanged = true
			}
			if !static && !under(event.Name, filepath.Join(root, c.Frontend)) {
				full = true
			}
			if timer == nil {
				timer = time.NewTimer(250 * time.Millisecond)
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(250 * time.Millisecond)
			}
			tick = timer.C
		case <-tick:
			tick = nil
			if !pending {
				continue
			}
			if cfg, err := load(root); err == nil {
				c = cfg
			} else {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			var err error
			if !wasmChanged && !full && running != nil {
				err = refreshStatic(root, c, assets)
			} else {
				err = rebuild(full || running == nil)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "build failed (previous app retained):", err)
			}
			pending = false
			full = false
			wasmChanged = false
		}
	}
}
