package auth

import (
	"testing"
	"github.com/google/uuid"
	"time"
	"net/http"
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


func TestGetBearerToken(t *testing.T) {
	header := "Bearer sometokenvalue"
	expectedToken := "sometokenvalue"

	headers := http.Header{}
	headers.Set("Authorization", header)

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("GetBearerToken failed: %v", err)
	}
	if token != expectedToken {
		t.Errorf("Expected token %v, got %v", expectedToken, token)
	}
}

