package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type convertResponse struct {
	Input  string `json:"input"`
	Target string `json:"target"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

// convertHandler answers GET /convert?value=1987&to=roman.
func convertHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	value := strings.TrimSpace(q.Get("value"))
	to := q.Get("to")
	if to == "" {
		to = "roman"
	}
	resp := convertResponse{Input: value, Target: to}
	out, err := Convert(value, to)
	if err != nil {
		resp.Error = err.Error()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
		return
	}
	resp.Output = out
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// serve starts the read-only conversion endpoint.
func serve(addr string, log io.Writer) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/convert", convertHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	fmt.Fprintf(log, "listening on %s\n", addr)
	return srv.ListenAndServe()
}

// fetchConvert is the small client used by callers and tests.
func fetchConvert(base, value, to string) (string, error) {
	endpoint := strings.TrimRight(base, "/") + "/convert?" + url.Values{"value": {value}, "to": {to}}.Encode()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(endpoint)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var body convertResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("convert: %s", body.Error)
	}
	return body.Output, nil
}
