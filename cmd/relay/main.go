package main

import (
	"log"
	"os"

	"github.com/mgl-pub/relay-engine/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Printf("relay-engine stopped: %v", err)
		os.Exit(1)
	}
}
