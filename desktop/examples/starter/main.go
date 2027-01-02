//go:build !js

package main

import (
	"embed"
	"log"

	"github.com/23jdd/Linear/desktop"
	"github.com/23jdd/Linear/desktop/examples/starter/services"
)

//go:embed assets/*
var assets embed.FS

func main() {
	app := desktop.New(&desktop.Options{
		Title: "linear-starter",
		Width: 840, Height: 680,
		Assets: assets,
	})
	if err := app.RegisterService(&services.StarterService{}); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
