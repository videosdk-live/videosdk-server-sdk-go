package videosdk

import (
	"strings"
	"testing"
)

func TestNormalizeAPIErrorKinds(t *testing.T) {
	ctx := struct{ method, path string }{"GET", "/v2/rooms"}

	auth := normalizeAPIError(401, map[string]any{"error": "nope"}, ctx.method, ctx.path, "")
	eq(t, auth.Kind, KindAuthentication)
	eq(t, auth.HTTPStatus, 401)
	eq(t, auth.Message, "nope")

	eq(t, normalizeAPIError(403, map[string]any{}, ctx.method, ctx.path, "").Kind, KindPermission)
	eq(t, normalizeAPIError(404, map[string]any{}, ctx.method, ctx.path, "").Kind, KindNotFound)
	eq(t, normalizeAPIError(402, map[string]any{"message": "Room not found."}, ctx.method, ctx.path, "").Kind, KindNotFound)
	eq(t, normalizeAPIError(400, map[string]any{}, ctx.method, ctx.path, "").Kind, KindValidation)
	eq(t, normalizeAPIError(409, map[string]any{}, ctx.method, ctx.path, "").Kind, KindConflict)
	eq(t, normalizeAPIError(429, map[string]any{}, ctx.method, ctx.path, "").Kind, KindRateLimit)
}

func TestNormalizeAPIErrorMessageAndCode(t *testing.T) {
	eq(t, normalizeAPIError(400, map[string]any{"message": "m"}, "GET", "/x", "").Message, "m")
	eq(t, normalizeAPIError(400, map[string]any{"error": "e"}, "GET", "/x", "").Message, "e")
	eq(t, normalizeAPIError(400, "plain string", "GET", "/x", "").Message, "plain string")

	withCode := normalizeAPIError(400, map[string]any{"message": "m", "code": "INVALID_TOKEN"}, "GET", "/x", "")
	eq(t, withCode.Code, "INVALID_TOKEN")
}

func TestNormalizeAPIErrorFallbackMessage(t *testing.T) {
	err := normalizeAPIError(500, map[string]any{}, "GET", "/x", "")
	if !strings.Contains(err.Message, "500") {
		t.Fatalf("expected fallback message to mention 500, got %q", err.Message)
	}
}

func TestErrorHelpers(t *testing.T) {
	err := normalizeAPIError(404, map[string]any{"message": "gone"}, "POST", "/v2/sip/call", "")
	if !IsNotFound(err) {
		t.Fatal("IsNotFound should be true for a 404")
	}
	e, ok := AsError(err)
	if !ok {
		t.Fatal("AsError should extract the *Error")
	}
	eq(t, e.Method, "POST")
	eq(t, e.Path, "/v2/sip/call")
}
