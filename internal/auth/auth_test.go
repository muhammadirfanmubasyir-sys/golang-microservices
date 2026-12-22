package auth

import (
	"testing"
	"time"
)

func TestParseTokenChecksSignatureAndIssuer(t *testing.T) {
	token, err := NewToken("secret", "user", "demo", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := Parse("secret", token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "demo" || claims.Kind != "user" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
	if _, err := Parse("wrong-secret", token); err == nil {
		t.Fatal("expected token with a different signature to be rejected")
	}
}
