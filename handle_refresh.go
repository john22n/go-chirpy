package main

import (
	"net/http"
	"time"

	"github.com/john22n/go-chirpy/internal/auth"
)

type ResponseBody struct {
	Token string `json:"token"`
}

func (cfg *apiConfig) handleRefresh(w http.ResponseWriter, r *http.Request) {
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "missing auth header", err)
		return
	}

	user, err := cfg.database.GetUserFromRefreshToken(r.Context(), bearerToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "token unauthorized", err)
		return
	}

	generatedToken, err := auth.MakeJWT(user.ID, cfg.Secret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error generating token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, ResponseBody{
		Token: generatedToken,
	})
}
