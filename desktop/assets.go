//go:build !js

package desktop

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

const bootPage = `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Linear Desktop</title></head><body><main id="linear-app"></main><script src="/wasm_exec.js"></script><script>
(async()=>{try{const url=new URL(location.href);const token=url.searchParams.get('__linear_window');if(token&&/^[0-9a-f]{64}$/.test(token)){sessionStorage.setItem('__linear_window',token);url.searchParams.delete('__linear_window');history.replaceState(null,'',url)}window.__linearWindow=sessionStorage.getItem('__linear_window')||'';if(window.__linearWindow){const changes=new EventSource('/__linear/window-events/'+window.__linearWindow);changes.addEventListener('reload',()=>{changes.close();location.reload()});changes.addEventListener('error',()=>{if(changes.readyState===EventSource.CLOSED)changes.close()})}}catch(e){window.__linearWindow=''}try{const go=new Go();const response=await fetch('/app.wasm');if(!response.ok)throw new Error('WASM load failed');const result=await WebAssembly.instantiateStreaming(response,go.importObject);await go.run(result.instance)}catch(e){document.getElementById('linear-app').textContent=String(e);console.error(e)}})();
</script>%s</body></html>`

const reloadScript = `<script>const changes=new EventSource('/__linear/reload');changes.addEventListener('reload',()=>location.reload());</script>`

func hasWASM(assets fs.FS) bool {
	for _, name := range []string{"app.wasm", "app.wasm.gz"} {
		if info, err := fs.Stat(assets, name); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}

func serveAssets(assets fs.FS, dev bool, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", 405)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name != "" && fs.ValidPath(name) && name != "revision" && !strings.HasPrefix(path.Base(name), ".") && !strings.HasSuffix(name, ".gz") {
		if name == "app.wasm" && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			if data, err := fs.ReadFile(assets, "app.wasm.gz"); err == nil {
				w.Header().Set("Content-Type", "application/wasm")
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Vary", "Accept-Encoding")
				w.Header().Set("Content-Length", fmt.Sprint(len(data)))
				if r.Method == http.MethodGet {
					_, _ = w.Write(data)
				}
				return
			}
		}
		if data, err := fs.ReadFile(assets, name); err == nil {
			content := mime.TypeByExtension(path.Ext(name))
			if name == "app.wasm" {
				content = "application/wasm"
			}
			if name == "wasm_exec.js" {
				content = "text/javascript; charset=utf-8"
			}
			if content != "" {
				w.Header().Set("Content-Type", content)
			}
			http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
			return
		}
		if name == "app.wasm" {
			if data, err := fs.ReadFile(assets, "app.wasm.gz"); err == nil {
				reader, err := gzip.NewReader(bytes.NewReader(data))
				if err != nil {
					http.Error(w, "invalid compressed WASM", 500)
					return
				}
				defer reader.Close()
				w.Header().Set("Content-Type", "application/wasm")
				w.Header().Set("Vary", "Accept-Encoding")
				if r.Method == http.MethodGet {
					_, _ = io.Copy(w, reader)
				}
				return
			}
		}
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'; base-uri 'self'; object-src 'none'")
	if r.Method == http.MethodHead {
		return
	}
	extra := ""
	if dev {
		extra = reloadScript
	}
	_, _ = fmt.Fprintf(w, bootPage, extra)
}

func serveReload(assets fs.FS, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	start, _ := fs.ReadFile(assets, "revision")
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			current, _ := fs.ReadFile(assets, "revision")
			if !bytes.Equal(start, current) {
				_, _ = fmt.Fprint(w, "event: reload\ndata: 1\n\n")
				flusher.Flush()
				return
			}
		}
	}
}
