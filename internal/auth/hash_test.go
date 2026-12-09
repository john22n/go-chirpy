package auth

import (
	"fmt"
	"testing"
)

func TestHashing(t *testing.T) {
	password := "johnnoriega22IsWorthHiring"
	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	want, err := CheckPasswordHash(password, hashedPassword)
	if err != nil {
		t.Fatal(err)
	}

	if want == false {
		t.Error("password hash creation failed")
	}
	fmt.Printf("t: hashing passed %v\n", t)
}
