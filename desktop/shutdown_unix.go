//go:build (linux || darwin) && !js

package desktop

import (
	"os"
	"os/signal"
	"syscall"
)

// Graceful termination allows process backends to stop their isolated browser
// groups when the CLI restarts a native build or the user presses Ctrl+C.
func watchAppTermination(a *App) func() {
	signals := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-signals:
			_ = a.Close()
		case <-done:
		}
	}()
	return func() { signal.Stop(signals); close(done) }
}
