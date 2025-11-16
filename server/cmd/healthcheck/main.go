package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
)

var Addr = flag.String("address", "", "The address to send healthchecks to")

func main() {
	flag.Parse()

	if Addr == nil || *Addr == "" || !strings.HasPrefix(*Addr, "http://") {
		log.Fatalf("addr must be defined and have a valid protocol")
	}

	resp, err := http.Get(*Addr)
	if err != nil {
		log.Fatalf("failed to send healthcheck: %v", err)
	}

	if resp.StatusCode != 200 {
		log.Fatalf("healthcheck failed with status %s", resp.Status)
	}

	log.Print("healthcheck successful")
	os.Exit(0)
}
