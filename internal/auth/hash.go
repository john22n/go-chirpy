// Package auth authenticates users
package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	argonParams := *argon2id.DefaultParams
	hashedPassword, err := argon2id.CreateHash(password, &argonParams)
	if err != nil {
		return "", fmt.Errorf("error creating hash: %w", err)
	}
	return hashedPassword, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}
