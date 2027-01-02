//go:build !js

// Command linear provides the Linear desktop and Web development CLI.
package main

import (
	"log"
	"os"

	"github.com/23jdd/Linear/internal/desktopcli"
)

func main() {
	if err := desktopcli.Run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
