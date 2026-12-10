package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConvertHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(convertHandler))
	defer srv.Close()
	got, err := fetchConvert(srv.URL, "1987", "roman")
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if got != "MCMLXXXVII" {
		t.Fatalf("got %q, want MCMLXXXVII", got)
	}
}

func TestConvertHandlerRejectsRange(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(convertHandler))
	defer srv.Close()
	if _, err := fetchConvert(srv.URL, "0", "roman"); err == nil {
		t.Fatal("expected an error for value 0")
	}
}

func TestConvertHandlerRejectsMethod(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/convert?value=4&to=roman", nil)
	convertHandler(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
