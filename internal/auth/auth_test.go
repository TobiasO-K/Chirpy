package auth

import (
	"testing"
	"github.com/google/uuid"
	"time"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "securepassword123"

	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	match, err := CheckPasswordHash(password, hashedPassword)
	if err != nil {
		t.Fatalf("CheckPasswordHash failed: %v", err)
	}

	if !match {
		t.Errorf("Expected password to match hash, but it did not")
	}
}



func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "testsecret"
	expiresIn := time.Hour

	token, err := MakeJWT(userID, tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	returnedUserID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}

	if returnedUserID != userID {
		t.Errorf("Expected userID %v, got %v", userID, returnedUserID)
	}
}


