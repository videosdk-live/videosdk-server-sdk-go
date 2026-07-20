package videosdk

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"testing"
)

func signWebhook(t *testing.T, body []byte) (sig, pubPEM string, priv *rsa.PrivateKey) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	mustNil(t, err)
	hashed := sha256.Sum256(body)
	raw, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, hashed[:])
	mustNil(t, err)
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	mustNil(t, err)
	pubPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	return base64.StdEncoding.EncodeToString(raw), pubPEM, priv
}

func TestWebhookVerifySync(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{}))
	body := []byte(`{"webhookType":"recording-stopped","data":{"recordingId":"rec1"}}`)
	sig, pub, _ := signWebhook(t, body)

	event, err := c.Webhooks.VerifySync(body, sig, pub)
	mustNil(t, err)
	eq(t, event.Type, "recording-stopped")
	eq(t, event.WebhookType, "recording-stopped")
}

func TestWebhookVerifyRejectsMissingSignature(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{}))
	body := []byte(`{"type":"session-started"}`)
	_, pub, _ := signWebhook(t, body)
	if _, err := c.Webhooks.VerifySync(body, "", pub); err == nil {
		t.Fatal("expected an error for a missing signature")
	} else if !kindIs(err, KindWebhookVerification) {
		t.Fatalf("expected a webhook-verification error, got %v", err)
	}
}

func TestWebhookVerifyRejectsBadSignature(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{}))
	body := []byte(`{"type":"session-started"}`)
	_, pub, _ := signWebhook(t, body)
	bogus := base64.StdEncoding.EncodeToString([]byte("not-a-real-signature"))
	if _, err := c.Webhooks.VerifySync(body, bogus, pub); err == nil {
		t.Fatal("expected an error for an invalid signature")
	}
}
