package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/john22n/go-chirpy/internal/auth"
)

func (cfg *apiConfig) deleteChirpHandler(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("chirpID")
	parsedChirpID, err := uuid.Parse(chirpID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "error decoding id", err)
		return
	}

	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "error getting bearer token", err)
		return
	}

	userID, err := auth.ValidateJWT(bearerToken, cfg.Secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "not authorized", err)
		return
	}

	chirp, err := cfg.database.GetChirp(r.Context(), parsedChirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "chirp not found", err)
		return
	}

	if userID != chirp.UserID {
		respondWithError(w, http.StatusForbidden, "user doesnt match chirp", err)
		return
	}

	err = cfg.database.DeleteChirp(r.Context(), parsedChirpID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error deleting chirp", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
