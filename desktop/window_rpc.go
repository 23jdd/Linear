//go:build !js

package desktop

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
)

func (a *App) serveWindowEvents(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(response, "method not allowed", 405)
		return
	}
	w := a.windowByToken(strings.TrimPrefix(request.URL.Path, "/__linear/window-events/"))
	if w == nil {
		http.NotFound(response, request)
		return
	}
	flusher, ok := response.(http.Flusher)
	if !ok {
		http.Error(response, "streaming unsupported", 500)
		return
	}
	w.mu.Lock()
	signal := w.reload
	w.mu.Unlock()
	response.Header().Set("Content-Type", "text/event-stream")
	_, _ = io.WriteString(response, ": connected\n\n")
	flusher.Flush()
	w.pageConnected()
	defer w.pageDisconnected(10 * time.Second)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-request.Context().Done():
			return
		case <-w.ctx.Done():
			return
		case <-signal:
			_, _ = io.WriteString(response, "event: reload\ndata: 1\n\n")
			flusher.Flush()
			return
		case <-ticker.C:
			_, _ = io.WriteString(response, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}

func (a *App) windowByToken(token string) *Window {
	if len(token) != 64 {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for w := range a.windows {
		if w.token == token {
			return w
		}
	}
	return nil
}

func (a *App) serveWindow(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if request.Header.Get("Content-Type") != protocol.ContentType {
		http.Error(response, "expected MessagePack", http.StatusUnsupportedMediaType)
		return
	}
	w := a.windowByToken(strings.TrimPrefix(request.URL.Path, protocol.WindowPath))
	if w == nil {
		http.NotFound(response, request)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(response, request.Body, 16<<10))
	var c protocol.WindowCommand
	if err != nil || protocol.Decode(data, &c) != nil {
		http.Error(response, "invalid window command", http.StatusBadRequest)
		return
	}
	var result protocol.WindowResult
	switch c.Action {
	case "close":
		w.Close()
	case "show":
		if err = w.checkWindowAction(c.Action); err == nil {
			w.Show()
		}
	case "hide":
		if err = w.checkWindowAction(c.Action); err == nil {
			w.Hide()
		}
	case "reload":
		w.Reload()
	case "bounds":
		if c.Bounds.Width <= 0 || c.Bounds.Height <= 0 {
			err = errors.New("linear: invalid bounds")
		} else if err = w.checkWindowAction(c.Action); err == nil {
			w.SetBounds(c.Bounds)
		}
	case "minimize", "maximize", "restore", "state", "title", "frameless", "resizable", "topmost", "drag", "resize":
		result.State, err = w.control(request.Context(), c)
	default:
		err = errors.New("linear: unknown window command")
	}
	if err != nil {
		result.Error = err.Error()
	}
	body, err := protocol.Encode(result)
	if err != nil {
		http.Error(response, "cannot encode window response", 500)
		return
	}
	response.Header().Set("Content-Type", protocol.ContentType)
	_, _ = response.Write(body)
}
