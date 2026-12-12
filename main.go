package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

var (
	version = "0.1.0"
	feature = "pr-commit-b-20261212090630"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"version": version,
			"feature": feature,
		})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("e2e-hello " + version + " (" + feature + ")\n"))
	})
	log.Printf("e2e-hello listening on %s (version=%s feature=%s)", addr, version, feature)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
