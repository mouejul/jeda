package jwtutil

import (
	"errors"
	"testing"
	"time"
)

const testSecret = "test-secret-at-least-32-characters-long"

func TestAccessTokenAcceptedAsAccess(t *testing.T) {
	token, err := GenerateAccessToken("user-1", "user", testSecret, time.Minute)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	claims, err := ValidateToken(token, testSecret, TypeAccess)
	if err != nil {
		t.Fatalf("expected access token to be valid, got: %v", err)
	}
	if claims.UserID != "user-1" {
		t.Fatalf("expected user-1, got %s", claims.UserID)
	}
}

func TestRefreshTokenRejectedAsAccess(t *testing.T) {
	token, err := GenerateRefreshToken("user-1", testSecret, time.Hour)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	_, err = ValidateToken(token, testSecret, TypeAccess)
	if !errors.Is(err, ErrWrongTokenType) {
		t.Fatalf("expected ErrWrongTokenType, got: %v", err)
	}
}

func TestAccessTokenRejectedAsRefresh(t *testing.T) {
	token, err := GenerateAccessToken("user-1", "user", testSecret, time.Minute)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	_, err = ValidateToken(token, testSecret, TypeRefresh)
	if !errors.Is(err, ErrWrongTokenType) {
		t.Fatalf("expected ErrWrongTokenType, got: %v", err)
	}
}