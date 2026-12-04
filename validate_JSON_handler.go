package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func validateJSONHandler(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Body string `json:"body"`
	}
	type responseBody struct {
		CleanedBody string `json:"cleaned_body"`
		Valid       bool   `json:"valid"`
	}

	decoder := json.NewDecoder(r.Body)
	params := requestBody{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "couldnt decode parameters", err)
		return
	}

	const maxChirpLength = 140

	if len(params.Body) > maxChirpLength {
		respondWithError(w, http.StatusBadRequest, "chirp is too long", nil)
		return
	}

	respondWithJSON(w, 200, responseBody{
		CleanedBody: profaneHandler(params.Body),
		Valid:       true,
	})
}

func profaneHandler(s string) string {
	replacementWord := "****"
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	sentenceSlice := strings.Split(s, " ")

	for i, word := range sentenceSlice {
		lowered := strings.ToLower(word)
		if _, ok := badWords[lowered]; ok {
			sentenceSlice[i] = replacementWord
		}
	}

	return strings.Join(sentenceSlice, " ")
}
