package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenManagerAndPassword(t *testing.T) {
	hash, err := HashPassword("Pabrik2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if !CheckPassword(hash, "Pabrik2026!") {
		t.Fatal("expected password match")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("expected mismatch")
	}

	tm := NewTokenManager("super-secret-key-123456", 15*time.Minute, 24*time.Hour)
	uid := uuid.New()
	eid := uuid.New()
	access, refresh, err := tm.IssuePair(uid, &eid, "op001", "EMPLOYEE", "dev-abc")
	if err != nil {
		t.Fatalf("issue pair: %v", err)
	}

	claims, err := tm.Parse(access, "access")
	if err != nil {
		t.Fatalf("parse access: %v", err)
	}
	if claims.UserID != uid || claims.DeviceID != "dev-abc" || claims.Role != "EMPLOYEE" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := tm.Parse(refresh, "access"); err == nil {
		t.Fatal("expected refresh token to fail when parsed as access")
	}
}
