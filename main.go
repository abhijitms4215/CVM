// attestation-server is a small HTTP wrapper around the Azure
// AttestationClient binary. GET /api/attest runs the client and returns its
// stdout as JSON (wrapped as {"token":"…"} if the output isn't already JSON).
// GET / serves the embedded index.html UI.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

//go:embed index.html
var indexHTML []byte

var (
	addr            = flag.String("addr", ":8080", "listen address")
	clientPath      = flag.String("client", "/usr/local/bin/AttestationClient", "path to AttestationClient")
	defaultEndpoint = flag.String("default-endpoint",
		"https://london756061b9e01d4ff3.weu.attest.azure.net",
		"attestation endpoint used when ?endpoint= is omitted")
	timeout = flag.Duration("timeout", 30*time.Second, "per-request child-process timeout")
)

func main() {
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/attest", handleAttest)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	log.Printf("attestation-server listening on %s (client=%q)", *addr, *clientPath)
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

func handleAttest(w http.ResponseWriter, r *http.Request) {
	endpoint := strings.TrimSpace(r.URL.Query().Get("endpoint"))
	if endpoint == "" {
		endpoint = *defaultEndpoint
	}
	u, err := url.ParseRequestURI(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid endpoint URL: " + endpoint})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), *timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, *clientPath, "-o", "token", "-a", u.String())
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	if err := cmd.Run(); err != nil {
		status := http.StatusBadGateway
		if ctx.Err() == context.DeadlineExceeded {
			status = http.StatusGatewayTimeout
		}
		writeJSON(w, status, map[string]string{
			"error": fmt.Sprintf("AttestationClient failed: %v: %s", err, strings.TrimSpace(stderr.String())),
		})
		return
	}

	body := bytes.TrimSpace(stdout.Bytes())
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if json.Valid(body) {
		_, _ = w.Write(body)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"token": string(body)})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
