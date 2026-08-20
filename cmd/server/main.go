package main

import (
	"log"
	"net/http"
	"os"

	"example.com/protocol-run-coordinator/internal/audit"
	"example.com/protocol-run-coordinator/internal/httpapi"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/review"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
	"example.com/protocol-run-coordinator/internal/summary"
	"example.com/protocol-run-coordinator/internal/timeline"
)

func main() {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	runs := run.NewService(memory, protocols, ids)
	server := httpapi.New(
		memory, protocols, runs, review.NewService(runs, memory),
		summary.NewService(protocols, memory),
		audit.NewService(memory),
		timeline.NewService(memory),
	)
	address := os.Getenv("PROTOCOL_ADDR")
	if address == "" {
		address = "127.0.0.1:18085"
	}
	log.Printf("protocol run coordinator listening on %s", address)
	if err := http.ListenAndServe(address, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
