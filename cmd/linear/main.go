//go:build !js

// Command linear builds and serves an ordinary Go WASM application with the
// private boot document and Go runtime loader. The app contains only Go.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/23jdd/Linear/internal/desktopcli"
)

const boot = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Linear</title></head>
<body><main id="linear-app"></main>
<script src="/wasm_exec.js"></script>
<script>
(async()=>{const go=new Go();try{
 const response=await fetch("/app.wasm");
 if(!response.ok)throw new Error("Unable to load application");
 const result=await WebAssembly.instantiateStreaming(response,go.importObject);
 await go.run(result.instance);
}catch(e){document.getElementById("linear-app").textContent=String(e);console.error(e)}})();
</script></body></html>`

func main() {
	if len(os.Args) > 1 && desktopcli.IsCommand(os.Args[1]) {
		if err := desktopcli.Run(os.Args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: go run ./cmd/linear [-addr 127.0.0.1:8080] ./path/to/app")
	}
	if err := run(*addr, flag.Arg(0)); err != nil {
		log.Fatal(err)
	}
}
func run(addr, target string) error {
	dir, err := os.MkdirTemp("", "linear-app-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	wasm := filepath.Join(dir, "app.wasm")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", wasm, target)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	log.Printf("Building %s (GOOS=js GOARCH=wasm)", target)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build WASM: %w", err)
	}
	runtimeJS := filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js")
	if _, err := os.Stat(runtimeJS); err != nil {
		runtimeJS = filepath.Join(runtime.GOROOT(), "misc", "wasm", "wasm_exec.js")
	}
	if _, err := os.Stat(runtimeJS); err != nil {
		return fmt.Errorf("cannot locate wasm_exec.js: %w", err)
	}
	mux := http.NewServeMux()
	// Route URLs are resolved in the WASM application, including direct visits.
	// The more-specific WASM and runtime loader handlers still take precedence.
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, boot)
	})
	mux.HandleFunc("GET /app.wasm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/wasm")
		http.ServeFile(w, r, wasm)
	})
	mux.HandleFunc("GET /wasm_exec.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeFile(w, r, runtimeJS)
	})
	log.Printf("Linear app: http://%s", addr)
	server := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}
