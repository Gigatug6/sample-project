package auth

import (
	"testing"
	"time"
)

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "correct horse") {
		t.Fatal("valid password rejected")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("invalid password accepted")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	m := NewManager([]byte("0123456789abcdef"), time.Hour, "session", false)
	tok, err := m.Issue("user-1")
	if err != nil {
		t.Fatal(err)
	}
	id, err := m.Verify(tok)
	if err != nil || id != "user-1" {
		t.Fatalf("got (%q, %v), want (user-1, nil)", id, err)
	}
}

func TestTokenRejected(t *testing.T) {
	m := NewManager([]byte("0123456789abcdef"), time.Hour, "session", false)
	other := NewManager([]byte("another-secret-xx"), time.Hour, "session", false)
	expired := NewManager([]byte("0123456789abcdef"), -time.Minute, "session", false)

	forged, _ := other.Issue("user-1")
	old, _ := expired.Issue("user-1")

	for name, tok := range map[string]string{"forged": forged, "expired": old, "garbage": "not-a-jwt"} {
		if _, err := m.Verify(tok); err == nil {
			t.Errorf("%s token was accepted", name)
		}
	}
}
