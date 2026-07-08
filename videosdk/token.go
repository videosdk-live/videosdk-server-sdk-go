package videosdk

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The VideoSDK API authenticates server requests with a JWT that is HS256-signed
// with the project secret and carries the public API key in its payload. This SDK
// signs tokens locally — there is no network call — and sends them as
// `Authorization: <token>` (a raw JWT, with no "Bearer" prefix).

// DefaultTokenTTL is the token lifetime used when none is specified.
const DefaultTokenTTL = 24 * time.Hour

// GenerateTokenParams configures [GenerateToken].
type GenerateTokenParams struct {
	// APIKey is the project API key (public). Embedded in the payload as `apikey`. Required.
	APIKey string
	// SecretKey is the project secret (private). Used to HS256-sign the token; never sent. Required.
	SecretKey string
	// Permissions are permission claims. Defaults to ["allow_join", "allow_mod"].
	Permissions []string
	// Roles are role claims. Defaults to ["crawler"], required by the v2 REST APIs for management requests.
	Roles []string
	// Version is the token version. Defaults to 2, which the v2 REST APIs require.
	Version *int
	// ExpiresIn is the token lifetime. Defaults to [DefaultTokenTTL] (24h).
	ExpiresIn time.Duration
	// Claims are extra custom claims merged into the payload (e.g. participantId, roomId).
	Claims map[string]any
}

// TokenClaims is a decoded view of a token payload.
type TokenClaims struct {
	APIKey      string
	Permissions []string
	Roles       []string
	Version     int
	IssuedAt    int64 // `iat`, Unix seconds
	ExpiresAt   int64 // `exp`, Unix seconds
	// Raw holds every claim as decoded from JSON, including custom ones.
	Raw map[string]any
}

var durationUnitSeconds = map[byte]int64{
	's': 1, 'm': 60, 'h': 3600, 'd': 86400, 'w': 604800, 'y': 31536000,
}

var expiresInRe = regexp.MustCompile(`^(\d+)\s*([smhdwy])?$`)

// ParseExpiresIn converts a duration string such as "30s", "10m", "24h", "7d",
// "2w", or "1y" into a [time.Duration]. A bare number is interpreted as seconds.
func ParseExpiresIn(value string) (time.Duration, error) {
	m := expiresInRe.FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		return 0, fmt.Errorf(`videosdk: invalid expiresIn %q: use a number of seconds or a string like "24h", "7d"`, value)
	}
	amount, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("videosdk: invalid expiresIn %q: %w", value, err)
	}
	unit := byte('s')
	if m[2] != "" {
		unit = m[2][0]
	}
	return time.Duration(amount*durationUnitSeconds[unit]) * time.Second, nil
}

func base64urlEncode(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeSegment decodes a base64url JWT segment, tolerating padding and the
// standard base64 alphabet that some producers emit.
func decodeSegment(seg string) ([]byte, error) {
	seg = strings.TrimRight(seg, "=")
	seg = strings.ReplaceAll(seg, "+", "-")
	seg = strings.ReplaceAll(seg, "/", "_")
	return base64.RawURLEncoding.DecodeString(seg)
}

func signHS256(signingInput, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	return base64urlEncode(mac.Sum(nil))
}

// GenerateToken signs a JWT for authenticating against the VideoSDK v2 REST APIs.
// Send it as `Authorization: <token>` (a raw JWT, no "Bearer" prefix).
func GenerateToken(p GenerateTokenParams) (string, error) {
	if p.APIKey == "" {
		return "", newConfigError("GenerateToken: APIKey is required")
	}
	if p.SecretKey == "" {
		return "", newConfigError("GenerateToken: SecretKey is required")
	}

	ttl := p.ExpiresIn
	if ttl <= 0 {
		ttl = DefaultTokenTTL
	}
	iat := time.Now().Unix()
	exp := iat + int64(ttl/time.Second)

	permissions := p.Permissions
	if permissions == nil {
		permissions = []string{"allow_join", "allow_mod"}
	}
	roles := p.Roles
	if roles == nil {
		roles = []string{"crawler"}
	}
	version := 2
	if p.Version != nil {
		version = *p.Version
	}

	payload := map[string]any{
		"apikey":      p.APIKey,
		"permissions": permissions,
		"version":     version,
		"roles":       roles,
		"iat":         iat,
		"exp":         exp,
	}
	for k, v := range p.Claims {
		payload[k] = v
	}

	headerJSON, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", &Error{Kind: KindGeneric, Message: "failed to encode token header", cause: err}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", &Error{Kind: KindGeneric, Message: "failed to encode token payload", cause: err}
	}

	signingInput := base64urlEncode(headerJSON) + "." + base64urlEncode(payloadJSON)
	return signingInput + "." + signHS256(signingInput, p.SecretKey), nil
}

func claimsFromMap(m map[string]any) *TokenClaims {
	c := &TokenClaims{Raw: m}
	if s, ok := m["apikey"].(string); ok {
		c.APIKey = s
	}
	c.Permissions = toStringSlice(m["permissions"])
	c.Roles = toStringSlice(m["roles"])
	if v, ok := m["version"].(float64); ok {
		c.Version = int(v)
	}
	if v, ok := m["iat"].(float64); ok {
		c.IssuedAt = int64(v)
	}
	if v, ok := m["exp"].(float64); ok {
		c.ExpiresAt = int64(v)
	}
	return c
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// DecodeToken decodes (without verifying) a token's payload — useful for reading
// `exp` to decide whether a cached token needs regenerating. Returns an error if
// the token is malformed.
func DecodeToken(token string) (*TokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 || parts[1] == "" {
		return nil, newValidationError("malformed token: expected at least a 2-part JWT")
	}
	raw, err := decodeSegment(parts[1])
	if err != nil {
		return nil, newValidationError("malformed token payload: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, newValidationError("malformed token payload: %v", err)
	}
	return claimsFromMap(m), nil
}

// VerifyToken verifies an HS256 JWT against secret and returns its claims. It
// fails if the token is malformed, the signature doesn't match, or it has expired.
func VerifyToken(token, secret string) (*TokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return nil, &Error{Kind: KindAuthentication, Message: "malformed token: expected a 3-part JWT"}
	}
	expected := signHS256(parts[0]+"."+parts[1], secret)
	if !hmac.Equal([]byte(parts[2]), []byte(expected)) {
		return nil, &Error{Kind: KindAuthentication, Message: "invalid token signature"}
	}
	claims, err := DecodeToken(token)
	if err != nil {
		return nil, &Error{Kind: KindAuthentication, Message: "malformed token payload"}
	}
	if claims.ExpiresAt != 0 && time.Now().Unix() >= claims.ExpiresAt {
		return nil, &Error{Kind: KindAuthentication, Message: "token has expired"}
	}
	return claims, nil
}

/* --------------------------- access-token builder --------------------------- */

// Grant is a participant permission claim (an entry in the token's `permissions`).
type Grant string

const (
	// GrantAllowJoin lets the participant join the meeting directly.
	GrantAllowJoin Grant = "allow_join"
	// GrantAskJoin requires the participant to request to join (a host admits them).
	GrantAskJoin Grant = "ask_join"
	// GrantAllowMod lets the participant moderate (remove participants, control recordings, …).
	GrantAllowMod Grant = "allow_mod"
)

// AccessTokenBuilder fluently builds a VideoSDK access token. By default it builds
// a participant token (roles ["rtc"], version 2); call [AccessTokenBuilder.ForAPI]
// for a management token (roles ["crawler"]). Obtain one from [Client.AccessToken].
type AccessTokenBuilder struct {
	apiKey        string
	secret        string
	participantID string
	roomID        string
	grants        []Grant
	roles         []string
	ttl           time.Duration
	claims        map[string]any
}

// SetParticipant sets the `participantId` claim.
func (b *AccessTokenBuilder) SetParticipant(participantID string) *AccessTokenBuilder {
	b.participantID = participantID
	return b
}

// Grant adds one or more permission grants (deduplicated, insertion-ordered).
func (b *AccessTokenBuilder) Grant(grants ...Grant) *AccessTokenBuilder {
	for _, g := range grants {
		if !containsGrant(b.grants, g) {
			b.grants = append(b.grants, g)
		}
	}
	return b
}

// ForRoom scopes the token to a specific room (the `roomId` claim).
func (b *AccessTokenBuilder) ForRoom(roomID string) *AccessTokenBuilder {
	b.roomID = roomID
	return b
}

// ForAPI builds a management/API token (roles ["crawler"]) instead of a participant token.
func (b *AccessTokenBuilder) ForAPI() *AccessTokenBuilder {
	b.roles = []string{"crawler"}
	return b
}

// ExpiresIn sets the token lifetime.
func (b *AccessTokenBuilder) ExpiresIn(d time.Duration) *AccessTokenBuilder {
	b.ttl = d
	return b
}

// SetClaim attaches an arbitrary custom claim.
func (b *AccessTokenBuilder) SetClaim(key string, value any) *AccessTokenBuilder {
	if b.claims == nil {
		b.claims = map[string]any{}
	}
	b.claims[key] = value
	return b
}

// ToJWT signs and returns the token.
func (b *AccessTokenBuilder) ToJWT() (string, error) {
	if b.apiKey == "" || b.secret == "" {
		return "", newConfigError("AccessToken requires apiKey and secret")
	}
	claims := map[string]any{}
	for k, v := range b.claims {
		claims[k] = v
	}
	if b.participantID != "" {
		claims["participantId"] = b.participantID
	}
	if b.roomID != "" {
		claims["roomId"] = b.roomID
	}
	var permissions []string
	if len(b.grants) > 0 {
		permissions = make([]string, len(b.grants))
		for i, g := range b.grants {
			permissions[i] = string(g)
		}
	}
	version := 2
	return GenerateToken(GenerateTokenParams{
		APIKey:      b.apiKey,
		SecretKey:   b.secret,
		Permissions: permissions,
		Roles:       b.roles,
		Version:     &version,
		ExpiresIn:   b.ttl,
		Claims:      claims,
	})
}

func containsGrant(grants []Grant, g Grant) bool {
	for _, x := range grants {
		if x == g {
			return true
		}
	}
	return false
}
