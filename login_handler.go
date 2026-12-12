package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/john22n/go-chirpy/internal/auth"
	"github.com/john22n/go-chirpy/internal/database"
)

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	type responseBody struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
		IsChirpyRed  bool      `json:"is_chirpy_red"`
	}

	decoder := json.NewDecoder(r.Body)

	params := requestBody{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error decoding params", err)
		return
	}

	user, err := cfg.database.GetUser(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error getting user", err)
		return
	}

	isValidPassword, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if !isValidPassword || err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	usedExpiredTime := 30 * 24 * time.Hour
	generatedToken, err := auth.MakeJWT(user.ID, cfg.Secret, usedExpiredTime)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "error generating token", err)
		return
	}

	refreshToken := auth.MakeRefreshToken()
	createdRefreshToken, err := cfg.database.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(usedExpiredTime),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error generating refresh token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, responseBody{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        generatedToken,
		RefreshToken: createdRefreshToken.Token,
		IsChirpyRed:  user.IsChirpyRed,
	})
}
