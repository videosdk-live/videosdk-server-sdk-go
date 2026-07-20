package videosdk

import (
	"strings"
	"testing"
	"time"
)

func TestGenerateTokenSignsThreePartJWT(t *testing.T) {
	tok, err := GenerateToken(GenerateTokenParams{APIKey: "A", SecretKey: "S", ExpiresIn: time.Hour})
	mustNil(t, err)
	if parts := strings.Split(tok, "."); len(parts) != 3 {
		t.Fatalf("expected 3-part JWT, got %d parts", len(parts))
	}
}

func TestGenerateTokenDefaultsManagementRole(t *testing.T) {
	tok, err := GenerateToken(GenerateTokenParams{APIKey: "A", SecretKey: "S"})
	mustNil(t, err)
	claims, err := DecodeToken(tok)
	mustNil(t, err)
	if len(claims.Roles) != 1 || claims.Roles[0] != "crawler" {
		t.Fatalf("expected default roles [crawler], got %v", claims.Roles)
	}
	eq(t, claims.Version, 2)
}

func TestGenerateTokenRequiresCredentials(t *testing.T) {
	if _, err := GenerateToken(GenerateTokenParams{SecretKey: "S"}); err == nil {
		t.Fatal("expected error when APIKey missing")
	}
	if _, err := GenerateToken(GenerateTokenParams{APIKey: "A"}); err == nil {
		t.Fatal("expected error when SecretKey missing")
	}
}

func TestVerifyTokenRoundTrip(t *testing.T) {
	tok, err := GenerateToken(GenerateTokenParams{APIKey: "A", SecretKey: "secret", ExpiresIn: time.Hour})
	mustNil(t, err)

	claims, err := VerifyToken(tok, "secret")
	mustNil(t, err)
	eq(t, claims.APIKey, "A")

	if _, err := VerifyToken(tok, "wrong-secret"); err == nil {
		t.Fatal("expected verification to fail with the wrong secret")
	}
}

func TestVerifyTokenRejectsExpired(t *testing.T) {
	// Claims override the computed exp, letting us mint an already-expired token.
	tok, err := GenerateToken(GenerateTokenParams{
		APIKey:    "A",
		SecretKey: "S",
		Claims:    map[string]any{"exp": time.Now().Add(-time.Hour).Unix()},
	})
	mustNil(t, err)
	if _, err := VerifyToken(tok, "S"); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestAccessTokenBuilder(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{}))
	b, err := c.AccessToken()
	mustNil(t, err)

	tok, err := b.
		SetParticipant("user-1").
		Grant(GrantAllowJoin, GrantAllowMod).
		ForRoom("abcd-efgh-ijkl").
		ExpiresIn(15 * time.Minute).
		ToJWT()
	mustNil(t, err)

	claims, err := DecodeToken(tok)
	mustNil(t, err)
	if len(claims.Roles) != 1 || claims.Roles[0] != "rtc" {
		t.Fatalf("participant token should carry roles [rtc], got %v", claims.Roles)
	}
	pid, _ := claims.Raw["participantId"].(string)
	eq(t, pid, "user-1")
	rid, _ := claims.Raw["roomId"].(string)
	eq(t, rid, "abcd-efgh-ijkl")
}

func TestAccessTokenForAPIUsesManagementRole(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{}))
	b, err := c.AccessToken()
	mustNil(t, err)
	tok, err := b.ForAPI().ExpiresIn(10 * time.Minute).ToJWT()
	mustNil(t, err)
	claims, err := DecodeToken(tok)
	mustNil(t, err)
	if len(claims.Roles) != 1 || claims.Roles[0] != "crawler" {
		t.Fatalf("management token should carry roles [crawler], got %v", claims.Roles)
	}
}

func TestParseExpiresIn(t *testing.T) {
	cases := map[string]time.Duration{
		"30s": 30 * time.Second,
		"10m": 10 * time.Minute,
		"24h": 24 * time.Hour,
		"7d":  7 * 24 * time.Hour,
		"45":  45 * time.Second,
	}
	for in, want := range cases {
		got, err := ParseExpiresIn(in)
		mustNil(t, err)
		eq(t, got, want)
	}
	if _, err := ParseExpiresIn("nope"); err == nil {
		t.Fatal("expected error for an invalid duration")
	}
}
