package main

import (
	"log"

	"dnsense/internal/ui"
)

func main() {
	log.Println("Starting DNSense...")
	if err := ui.Run(); err != nil {
		log.Fatal(err)
	}
}
