package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChirpByteLimit(t *testing.T) {
	body := strings.Repeat("é", 70)
	if got, err := validateChirp(body); err != nil || got != body {
		t.Fatalf("140 bytes: got %q, %v; want unchanged body", got, err)
	}
	if _, err := validateChirp(body + "!"); err == nil {
		t.Error("accepted a 141-byte chirp")
	}
}

func TestChirpFilterPreservesOtherWordsAndSpacing(t *testing.T) {
	got, err := validateChirp("FoRnAx  sharbert kerfuffles KERFUFFLE")
	if err != nil {
		t.Fatal(err)
	}
	if want := "****  **** kerfuffles ****"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestInvalidAuthorReturnsBadRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/chirps?author_id=invalid&sort=desc", nil)
	w := httptest.NewRecorder()
	cfg := apiConfig{}
	cfg.getAllChirpsHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want 400", w.Code)
	}
}
