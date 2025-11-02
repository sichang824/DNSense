package main

import (
	"log"

	"dnsense/internal/ui"
)

func main() {
	log.Println("Starting DNS Scout...")
	if err := ui.Run(); err != nil {
		log.Fatal(err)
	}
}
