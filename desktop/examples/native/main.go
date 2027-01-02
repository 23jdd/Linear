//go:build !js

package main

import (
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/23jdd/Linear/desktop"
	"github.com/23jdd/Linear/desktop/examples/native/services"
)

//go:embed assets/*
var assets embed.FS

func main() {
	options := &desktop.Options{Title: "Linear Desktop", Width: 900, Height: 640, Assets: assets}
	switch os.Getenv("LINEAR_WINDOW_BACKEND") {
	case "chrome":
		options.Backend = desktop.ChromeAppMode()
	case "cef":
		options.Backend = desktop.CEF()
	case "":
		// A packaged executable may select its default backend through PE metadata.
		if backend := desktop.PackagedBackend(); runtime.GOOS == "windows" && (backend == "" || backend == "webview2") {
			options.MinWidth, options.MinHeight = 500, 380
		}
	case "webview2":
		options.Backend = desktop.WebView2()
		options.MinWidth, options.MinHeight = 500, 380
	default:
		log.Fatal("LINEAR_WINDOW_BACKEND must be webview2, chrome or cef")
	}
	app := desktop.New(options)
	if err := app.RegisterService(services.NewUserService(app.Resources())); err != nil {
		log.Fatal(err)
	}
	// Optional integration-test mode exercises the same authenticated native server.
	if os.Getenv("LINEAR_HEADLESS") == "1" {
		url, err := app.Start()
		if err != nil {
			log.Fatal(err)
		}
		log.Println(url)
		select {}
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
