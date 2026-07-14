package videosdk

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"strings"
	"sync"
)

// WebhookEvent is a verified webhook event. Its Type identifies which event occurred.
type WebhookEvent struct {
	// Type is the event type (e.g. "recording-stopped").
	Type string
	// WebhookType is an alias of Type.
	WebhookType string
	// Data is the event payload — unmarshal it into the shape for this Type.
	Data []byte
	// Raw is the full raw JSON body.
	Raw []byte
}

// WebhooksResource verifies inbound webhook signatures.
//
// Pass the raw, unparsed request body plus the videosdk-signature header.
// Signatures are RSA-SHA256 (base64) over the raw body; the signing public key is
// fetched automatically and cached.
type WebhooksResource struct {
	client    *Client
	pinnedKey string

	mu        sync.Mutex
	cachedKey string
}

type publicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

// GetPublicKey fetches (and caches) the RSA public key used to sign webhooks.
func (r *WebhooksResource) GetPublicKey(ctx context.Context, opts ...RequestOption) (string, error) {
	if r.pinnedKey != "" {
		return r.pinnedKey, nil
	}
	r.mu.Lock()
	if r.cachedKey != "" {
		key := r.cachedKey
		r.mu.Unlock()
		return key, nil
	}
	r.mu.Unlock()

	res, err := doJSONPtr[publicKeyResponse](ctx, r.client, http.MethodGet, "/v2/public/rsa-public-key", nil, opts...)
	if err != nil {
		return "", err
	}
	r.mu.Lock()
	r.cachedKey = res.PublicKey
	r.mu.Unlock()
	return res.PublicKey, nil
}

// Verify verifies a webhook and returns the typed event. rawBody MUST be the raw,
// unparsed body; signature is the videosdk-signature header. It returns a
// verification error if the signature is missing or invalid.
func (r *WebhooksResource) Verify(ctx context.Context, rawBody []byte, signature string, opts ...RequestOption) (*WebhookEvent, error) {
	key, err := r.GetPublicKey(ctx, opts...)
	if err != nil {
		return nil, err
	}
	return verifyWebhook(rawBody, signature, key)
}

// VerifySync verifies a webhook using an RSA public key (PEM) you already have
// (e.g. pinned in config). Same checks as [WebhooksResource.Verify].
func (r *WebhooksResource) VerifySync(rawBody []byte, signature, publicKey string) (*WebhookEvent, error) {
	return verifyWebhook(rawBody, signature, publicKey)
}

func webhookError(msg string) *Error {
	return &Error{Kind: KindWebhookVerification, Message: msg}
}

func verifyWebhook(rawBody []byte, signature, publicKey string) (*WebhookEvent, error) {
	if signature == "" {
		return nil, webhookError("missing webhook signature (the videosdk-signature header)")
	}
	pub, err := parseRSAPublicKey(publicKey)
	if err != nil {
		return nil, webhookError("webhook signature verification failed: " + err.Error())
	}
	sig, err := decodeSignature(signature)
	if err != nil {
		return nil, webhookError("webhook signature is not valid base64")
	}
	hashed := sha256.Sum256(rawBody)
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, hashed[:], sig); err != nil {
		return nil, webhookError("webhook signature is invalid")
	}

	parsed, err := parseWebhookBody(rawBody)
	if err != nil {
		return nil, err
	}
	return parsed, nil
}

func parseWebhookBody(rawBody []byte) (*WebhookEvent, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(rawBody, &m); err != nil {
		return nil, webhookError("webhook body is not valid JSON")
	}
	webhookType := unquoteJSONString(m["webhookType"])
	if webhookType == "" {
		webhookType = unquoteJSONString(m["type"])
	}
	return &WebhookEvent{
		Type:        webhookType,
		WebhookType: webhookType,
		Data:        m["data"],
		Raw:         rawBody,
	}, nil
}

func unquoteJSONString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return ""
	}
	return s
}

func decodeSignature(signature string) ([]byte, error) {
	signature = strings.TrimSpace(signature)
	if b, err := base64.StdEncoding.DecodeString(signature); err == nil {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(signature); err == nil {
		return b, nil
	}
	return base64.URLEncoding.DecodeString(signature)
}

// parseRSAPublicKey parses a PEM- or bare-base64-encoded SPKI/PKCS1 RSA public key.
func parseRSAPublicKey(key string) (*rsa.PublicKey, error) {
	var der []byte
	if block, _ := pem.Decode([]byte(key)); block != nil {
		der = block.Bytes
	} else {
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(key))
		if err != nil {
			return nil, errors.New("public key is not PEM or base64 DER")
		}
		der = b
	}
	if pub, err := x509.ParsePKIXPublicKey(der); err == nil {
		if rsaPub, ok := pub.(*rsa.PublicKey); ok {
			return rsaPub, nil
		}
		return nil, errors.New("public key is not an RSA key")
	}
	if rsaPub, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return rsaPub, nil
	}
	return nil, errors.New("could not parse RSA public key")
}
