//go:build !js

package desktop

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
	"github.com/23jdd/Linear/desktop/resources"
	"github.com/23jdd/Linear/desktop/rpc"
)

type Options struct {
	Title string
	// WebView2 uses DPI-independent outer-window sizes (96-DPI logical pixels).
	Width, Height                       int
	Assets                              fs.FS  // Contains app.wasm and wasm_exec.js (root or assets/).
	DataPath                            string // Optional WebView2 user data directory.
	Debug                               bool
	Backend                             WindowBackend // nil uses the platform default.
	Frameless, Transparent, AlwaysOnTop bool
	Resizable                           *bool // nil defaults to resizable.
	// Size constraints use the same units as Width and Height.
	MinWidth, MinHeight, MaxWidth, MaxHeight int
}

// Set by the CLI for debug builds.
var buildDebug string

// App owns the authenticated loopback listener, resources, services and windows.
type App struct {
	options                        Options
	registry                       *rpc.Registry
	resources                      *resources.Store
	mu                             sync.Mutex
	cond                           *sync.Cond
	server                         *http.Server
	serverCancel                   context.CancelFunc
	origin, session, cookie, entry string
	windows                        map[*Window]struct{}
	running, closing               bool
	firstErr                       error
}

func New(opt *Options) *App {
	var options Options
	if opt != nil {
		options = *opt
	}
	if options.Title == "" {
		options.Title = "Linear"
	}
	if options.Width <= 0 {
		options.Width = 1000
	}
	if options.Height <= 0 {
		options.Height = 700
	}
	a := &App{options: options, registry: rpc.New(), resources: resources.New(), windows: make(map[*Window]struct{})}
	a.cond = sync.NewCond(&a.mu)
	return a
}

func (a *App) RegisterService(service any) error { return a.registry.Register(service) }
func (a *App) Resources() *resources.Store       { return a.resources }
func randomToken() (string, error) {
	var b [32]byte
	_, err := rand.Read(b[:])
	return hex.EncodeToString(b[:]), err
}

// Start serves embedded assets and RPC without opening a window. Its bootstrap
// URL establishes an HttpOnly authentication cookie. Run calls Start automatically.
func (a *App) Start() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closing {
		return "", errors.New("linear: app is closed")
	}
	if a.server != nil {
		return a.entry, nil
	}
	assets := a.options.Assets
	devDir := os.Getenv("LINEAR_DEV_ASSETS")
	if devDir != "" {
		assets = os.DirFS(devDir)
	}
	if assets == nil {
		return "", errors.New("linear: no WASM assets configured")
	}
	if !hasWASM(assets) {
		if sub, err := fs.Sub(assets, "assets"); err == nil {
			assets = sub
		}
	}
	if !hasWASM(assets) {
		return "", errors.New("linear: missing app.wasm or app.wasm.gz (run linear build)")
	}
	for _, name := range []string{"wasm_exec.js"} {
		if info, err := fs.Stat(assets, name); err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("linear: missing asset %s (run linear build)", name)
		}
	}
	session, err := randomToken()
	if err != nil {
		return "", err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	a.origin = "http://" + listener.Addr().String()
	a.session = session
	a.cookie = "linear_" + session[:16]
	a.entry = a.origin + "/__linear/session/" + session
	serverContext, cancel := context.WithCancel(context.Background())
	a.serverCancel = cancel
	a.server = &http.Server{Handler: a.handler(assets, devDir != ""), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10, BaseContext: func(net.Listener) context.Context { return serverContext }}
	server := a.server
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.mu.Lock()
			if a.firstErr == nil {
				a.firstErr = err
			}
			a.mu.Unlock()
			_ = a.Close()
		}
	}()
	return a.entry, nil
}

func (a *App) handler(assets fs.FS, dev bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		if "http://"+r.Host != a.origin {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != a.origin {
			http.Error(w, "invalid origin", http.StatusForbidden)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "cross-site access denied", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/__linear/session/"+a.session && r.Method == http.MethodGet {
			http.SetCookie(w, &http.Cookie{Name: a.cookie, Value: a.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			target := "/"
			if token := r.URL.Query().Get("window"); token != "" && a.windowByToken(token) != nil {
				target += "?__linear_window=" + token
			}
			http.Redirect(w, r, target, http.StatusSeeOther)
			return
		}
		cookie, err := r.Cookie(a.cookie)
		if err != nil || cookie.Value != a.session {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("Origin") != a.origin {
			http.Error(w, "origin required", http.StatusForbidden)
			return
		}
		switch {
		case strings.HasPrefix(r.URL.Path, "/__linear/window-events/"):
			a.serveWindowEvents(w, r)
		case strings.HasPrefix(r.URL.Path, protocol.WindowPath):
			a.serveWindow(w, r)
		case strings.HasPrefix(r.URL.Path, protocol.RPCPath):
			a.registry.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, resources.Path):
			a.resources.ServeHTTP(w, r)
		case r.URL.Path == "/__linear/reload" && dev:
			serveReload(assets, w, r)
		case strings.HasPrefix(r.URL.Path, "/__linear/"):
			http.NotFound(w, r)
		default:
			serveAssets(assets, dev, w, r)
		}
	})
}

// Run returns when the last native window closes. An App is single-use.
func (a *App) Run() error {
	if _, err := a.Start(); err != nil {
		return err
	}
	a.mu.Lock()
	if a.running || a.closing {
		a.mu.Unlock()
		return errors.New("linear: app already running or closed")
	}
	if len(a.windows) == 0 {
		o := WindowOptions{Title: a.options.Title, Width: a.options.Width, Height: a.options.Height, Center: true, DataPath: a.options.DataPath,
			Frameless: a.options.Frameless, Transparent: a.options.Transparent, AlwaysOnTop: a.options.AlwaysOnTop, Resizable: a.options.Resizable,
			MinWidth: a.options.MinWidth, MinHeight: a.options.MinHeight, MaxWidth: a.options.MaxWidth, MaxHeight: a.options.MaxHeight}
		if err := o.validate(); err != nil {
			a.mu.Unlock()
			_ = a.Close()
			return err
		}
		token, err := randomToken()
		if err != nil {
			a.mu.Unlock()
			_ = a.Close()
			return err
		}
		w := newWindow(a, o)
		w.token = token
		a.windows[w] = struct{}{}
	}
	a.running = true
	defer watchAppTermination(a)()
	for w := range a.windows {
		a.startWindow(w)
	}
	for len(a.windows) != 0 {
		a.cond.Wait()
	}
	a.closing = true
	err := a.firstErr
	a.mu.Unlock()
	closeErr := a.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func (a *App) NewWindow(options WindowOptions) (*Window, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closing {
		return nil, errors.New("linear: app closed")
	}
	if options.Title == "" {
		options.Title = a.options.Title
	}
	if options.Width <= 0 {
		options.Width = a.options.Width
	}
	if options.Height <= 0 {
		options.Height = a.options.Height
	}
	if options.DataPath == "" {
		options.DataPath = a.options.DataPath
	}
	if err := options.validate(); err != nil {
		return nil, err
	}
	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	w := newWindow(a, options)
	w.token = token
	a.windows[w] = struct{}{}
	if a.running {
		a.startWindow(w)
	}
	return w, nil
}

func (a *App) startWindow(w *Window) {
	w.mu.Lock()
	w.started = true
	w.mu.Unlock()
	backend := w.options.Backend
	if backend == nil {
		backend = a.options.Backend
	}
	if backend == nil {
		backend = defaultBackend()
	}
	entry := a.entry + "?window=" + w.token
	debug := a.options.Debug || buildDebug == "1" || os.Getenv("LINEAR_DEV_ASSETS") != ""
	go func() {
		ctx := context.WithValue(w.ctx, windowReadyKey{}, (<-chan struct{})(w.pageLoaded))
		ctx = context.WithValue(ctx, windowGoneKey{}, (<-chan struct{})(w.pageGone))
		err := backend.Run(ctx, w.options, entry, debug, w.ready)
		w.finish()
		a.mu.Lock()
		if err != nil && a.firstErr == nil {
			a.firstErr = err
		}
		delete(a.windows, w)
		a.cond.Broadcast()
		a.mu.Unlock()
	}()
}

func (a *App) Close() error {
	a.mu.Lock()
	a.closing = true
	server := a.server
	a.server = nil
	serverCancel := a.serverCancel
	a.serverCancel = nil
	windows := make([]*Window, 0, len(a.windows))
	for w := range a.windows {
		windows = append(windows, w)
	}
	a.mu.Unlock()
	if serverCancel != nil {
		serverCancel()
	}
	for _, w := range windows {
		w.Close()
	}
	a.resources.Close()
	if server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			_ = server.Close()
			return err
		}
	}
	return nil
}
