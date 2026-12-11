package auth

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject:   userID.String(),
	})

	ss, err := token.SignedString([]byte(tokenSecret))
	return ss, err
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	var claims jwt.RegisteredClaims

	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}

	ss, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, err
	}

	parsedUUID, err := uuid.Parse(ss)
	if err != nil {
		return uuid.UUID{}, err
	}

	return parsedUUID, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	authSlice := strings.Split(authHeader, " ")
	if len(authSlice) != 2 || authSlice[0] != "Bearer" {
		return "", fmt.Errorf("error getting auth token")
	}
	authorization := authSlice[1]
	if authorization == "" {
		return "", fmt.Errorf("error getting auth token")
	}

	return authorization, nil
}

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	authSlice := strings.Split(authHeader, " ")
	if len(authSlice) != 2 || authSlice[0] != "ApiKey" {
		return "", fmt.Errorf("error getting apikey")
	}
	authorization := authSlice[1]
	if authorization == "" {
		return "", fmt.Errorf("error getting apikey")
	}

	return authorization, nil
}
