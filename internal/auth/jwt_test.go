package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWT(t *testing.T) {
	userID := uuid.New()
	secret := "john"
	expiresAt := 1 * time.Minute
	madeJWT, err := MakeJWT(userID, secret, expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	gotID, err := ValidateJWT(madeJWT, secret)
	if err != nil {
		t.Fatal(err)
	}

	if userID != gotID {
		t.Errorf("got %v, want %v", gotID, userID)
	}
}

func TestExpiredSecret(t *testing.T) {
	userID := uuid.New()
	secret := "john"
	expiresAt := -1 * time.Minute
	madeJWT, err := MakeJWT(userID, secret, expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateJWT(madeJWT, secret)
	if err == nil {
		t.Fatal("expected an error for expired token")
	}
}

func TestWrongSecret(t *testing.T) {
	userID := uuid.New()
	secret := "john"
	expiresAt := -1 * time.Minute
	madeJWT, err := MakeJWT(userID, secret, expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateJWT(madeJWT, "jim")
	if err == nil {
		t.Fatal("expected an error for wrong secret")
	}
}
