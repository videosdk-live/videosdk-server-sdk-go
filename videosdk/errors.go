package videosdk

import (
	"errors"
	"fmt"
	"time"
)

// ErrorKind classifies an [Error]. It mirrors the SDK's typed error categories
// and is derived from the HTTP status code for responses (or set directly for
// client-side failures like timeouts and misconfiguration).
type ErrorKind string

const (
	// KindGeneric is an error that doesn't map to a more specific kind.
	KindGeneric ErrorKind = "generic"
	// KindConfiguration means the client was constructed or used with invalid configuration.
	KindConfiguration ErrorKind = "configuration"
	// KindAuthentication is HTTP 401 — the token is missing/invalid or the account is inactive.
	KindAuthentication ErrorKind = "authentication"
	// KindPermission is HTTP 403 — authenticated but not permitted.
	KindPermission ErrorKind = "permission"
	// KindRateLimit is HTTP 429 — rate limited.
	KindRateLimit ErrorKind = "rate_limit"
	// KindValidation is HTTP 400 — request validation failed.
	KindValidation ErrorKind = "validation"
	// KindNotFound is HTTP 404 / 402 — resource not found (the API uses both).
	KindNotFound ErrorKind = "not_found"
	// KindConflict is HTTP 409 — conflicting/duplicate state.
	KindConflict ErrorKind = "conflict"
	// KindTimeout means the client-side request timeout elapsed.
	KindTimeout ErrorKind = "timeout"
	// KindWebhookVerification means a webhook signature could not be verified.
	KindWebhookVerification ErrorKind = "webhook_verification"
)

// Error is the single error type returned by the SDK. Use [errors.As] to inspect
// it, [errors.Is] against the Err* sentinels to match a kind, or the Is* helper
// predicates. The zero-value HTTPStatus (0) means the error did not come from an
// HTTP response (e.g. a network failure, timeout, or misconfiguration).
type Error struct {
	// Message is a human-readable description, normalized from the API's error body.
	Message string
	// Kind classifies the error (see [ErrorKind]).
	Kind ErrorKind
	// Code is a machine-readable error code returned by the API, when present.
	Code string
	// HTTPStatus is the response status code, or 0 for client-side errors.
	HTTPStatus int
	// RequestID is a server request id (from a response header), for support.
	RequestID string
	// Details is the raw parsed error body, for advanced inspection.
	Details any
	// Method is the HTTP method of the failing request.
	Method string
	// Path is the path of the failing request.
	Path string
	// RetryAfter is the server-requested cooldown parsed from the Retry-After
	// header on a 429 response (zero when absent).
	RetryAfter time.Duration

	cause error
}

// Error implements the error interface.
func (e *Error) Error() string {
	msg := e.Message
	if msg == "" {
		msg = "request failed"
	}
	switch {
	case e.Method != "" && e.HTTPStatus != 0:
		return fmt.Sprintf("videosdk: %s (%s %s, status %d)", msg, e.Method, e.Path, e.HTTPStatus)
	case e.HTTPStatus != 0:
		return fmt.Sprintf("videosdk: %s (status %d)", msg, e.HTTPStatus)
	case e.cause != nil:
		return fmt.Sprintf("videosdk: %s: %v", msg, e.cause)
	default:
		return "videosdk: " + msg
	}
}

// Unwrap exposes the underlying cause (network failure, context error, etc.).
func (e *Error) Unwrap() error { return e.cause }

// Is reports whether target is one of the kind sentinels (Err*) matching this
// error's Kind, enabling errors.Is(err, videosdk.ErrNotFound) and similar.
func (e *Error) Is(target error) bool {
	var t *Error
	if !errors.As(target, &t) {
		return false
	}
	// A bare sentinel carries only a Kind; match on it.
	if t.Message == "" && t.HTTPStatus == 0 && t.Kind != "" {
		return t.Kind == e.Kind
	}
	return e == t
}

// Kind sentinels for use with errors.Is, e.g. errors.Is(err, videosdk.ErrNotFound).
var (
	ErrConfiguration       = &Error{Kind: KindConfiguration}
	ErrAuthentication      = &Error{Kind: KindAuthentication}
	ErrPermission          = &Error{Kind: KindPermission}
	ErrRateLimit           = &Error{Kind: KindRateLimit}
	ErrValidation          = &Error{Kind: KindValidation}
	ErrNotFound            = &Error{Kind: KindNotFound}
	ErrConflict            = &Error{Kind: KindConflict}
	ErrTimeout             = &Error{Kind: KindTimeout}
	ErrWebhookVerification = &Error{Kind: KindWebhookVerification}
)

// AsError extracts a *[Error] from err if present.
func AsError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

func kindIs(err error, kind ErrorKind) bool {
	e, ok := AsError(err)
	return ok && e.Kind == kind
}

// IsNotFound reports whether err is a not-found (HTTP 404/402) error.
func IsNotFound(err error) bool { return kindIs(err, KindNotFound) }

// IsAuthentication reports whether err is an authentication (HTTP 401) error.
func IsAuthentication(err error) bool { return kindIs(err, KindAuthentication) }

// IsPermission reports whether err is a permission (HTTP 403) error.
func IsPermission(err error) bool { return kindIs(err, KindPermission) }

// IsValidation reports whether err is a validation (HTTP 400) error.
func IsValidation(err error) bool { return kindIs(err, KindValidation) }

// IsRateLimit reports whether err is a rate-limit (HTTP 429) error.
func IsRateLimit(err error) bool { return kindIs(err, KindRateLimit) }

// IsConflict reports whether err is a conflict (HTTP 409) error.
func IsConflict(err error) bool { return kindIs(err, KindConflict) }

// IsTimeout reports whether err is a client-side timeout error.
func IsTimeout(err error) bool { return kindIs(err, KindTimeout) }

/* ------------------------------ constructors ------------------------------ */

func newConfigError(format string, args ...any) *Error {
	return &Error{Kind: KindConfiguration, Message: fmt.Sprintf(format, args...)}
}

func newValidationError(format string, args ...any) *Error {
	return &Error{Kind: KindValidation, Message: fmt.Sprintf(format, args...)}
}

func newTimeoutError(method, path string, cause error, timeoutMs int) *Error {
	return &Error{
		Kind:    KindTimeout,
		Message: fmt.Sprintf("request timed out after %dms", timeoutMs),
		Method:  method,
		Path:    path,
		cause:   cause,
	}
}

func newNetworkError(method, path string, cause error) *Error {
	return &Error{
		Kind:    KindGeneric,
		Message: fmt.Sprintf("network request failed: %v", cause),
		Method:  method,
		Path:    path,
		cause:   cause,
	}
}

func kindForStatus(status int) ErrorKind {
	switch status {
	case 400:
		return KindValidation
	case 401:
		return KindAuthentication
	case 403:
		return KindPermission
	case 402, 404:
		return KindNotFound
	case 409:
		return KindConflict
	case 429:
		return KindRateLimit
	default:
		return KindGeneric
	}
}

// normalizeAPIError builds a typed *Error from a non-2xx response, pulling a
// human message and optional code out of the parsed body.
func normalizeAPIError(status int, body any, method, path, requestID string) *Error {
	message, code := extractMessageAndCode(body)
	if message == "" {
		message = fmt.Sprintf("request failed with status %d", status)
	}
	return &Error{
		Kind:       kindForStatus(status),
		Message:    message,
		Code:       code,
		HTTPStatus: status,
		RequestID:  requestID,
		Details:    body,
		Method:     method,
		Path:       path,
	}
}

// extractMessageAndCode pulls a message + optional code from an arbitrary parsed
// error body: a string, or an object with message/error/msg/statusMessage and
// code/errorCode fields.
func extractMessageAndCode(body any) (message, code string) {
	switch b := body.(type) {
	case nil:
		return "", ""
	case string:
		return b, ""
	case map[string]any:
		for _, k := range []string{"message", "error", "msg", "statusMessage"} {
			if s, ok := b[k].(string); ok && s != "" {
				message = s
				break
			}
		}
		for _, k := range []string{"code", "errorCode"} {
			if s, ok := b[k].(string); ok && s != "" {
				code = s
				break
			}
		}
		return message, code
	default:
		return fmt.Sprintf("%v", b), ""
	}
}
