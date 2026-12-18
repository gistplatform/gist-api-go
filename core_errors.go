package gist

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// Error is the base SDK error for API and transport failures. Local argument
// validation failures use ArgumentError instead and never implement Error.
type Error struct {
	Message string
}

func (e *Error) Error() string { return e.Message }

// ArgumentError reports a local argument validation failure before any I/O.
type ArgumentError struct {
	Message string
}

func (e *ArgumentError) Error() string { return e.Message }

// ConnectionError wraps a transport or network failure and retains its cause.
type ConnectionError struct {
	Message string
	Cause   error
}

func (e *ConnectionError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return fmt.Sprintf("%T: %s", e.Cause, e.Cause.Error())
	}
	return "connection error"
}

// Unwrap exposes the originating transport failure for errors.Is/errors.As.
func (e *ConnectionError) Unwrap() error { return e.Cause }

// As lets errors.As match the base SDK Error type.
func (e *ConnectionError) As(target any) bool {
	if t, ok := target.(**Error); ok {
		*t = &Error{Message: e.Error()}
		return true
	}
	return false
}

// APIError represents a non-2xx HTTP response, invalid successful JSON, a 2xx
// errors body, or an unexpected non-object successful result for an object call.
type APIError struct {
	Status  int
	Headers map[string][]string
	Body    string
	Errors  []map[string]any
	Code    any
	Message string
}

func (e *APIError) Error() string { return e.Message }

// GoString keeps raw server responses out of diagnostic formatting.
func (e APIError) GoString() string {
	return fmt.Sprintf("gist.APIError{Status:%d, Message:%q}", e.Status, e.Message)
}

// As lets errors.As match the base SDK Error type.
func (e *APIError) As(target any) bool {
	if t, ok := target.(**Error); ok {
		*t = &Error{Message: e.Message}
		return true
	}
	return false
}

// BadRequestError is returned for HTTP 400.
type BadRequestError struct{ *APIError }

func (e *BadRequestError) Unwrap() error { return e.APIError }

// AuthenticationError is returned for HTTP 401.
type AuthenticationError struct{ *APIError }

func (e *AuthenticationError) Unwrap() error { return e.APIError }

// PermissionError is returned for HTTP 403.
type PermissionError struct{ *APIError }

func (e *PermissionError) Unwrap() error { return e.APIError }

// NotFoundError is returned for HTTP 404.
type NotFoundError struct{ *APIError }

func (e *NotFoundError) Unwrap() error { return e.APIError }

// UnprocessableEntityError is returned for HTTP 422 and for 2xx errors bodies.
type UnprocessableEntityError struct{ *APIError }

func (e *UnprocessableEntityError) Unwrap() error { return e.APIError }

// RateLimitError is returned for HTTP 429 and includes rate-limit metadata.
type RateLimitError struct {
	*APIError
	Limit   *int
	ResetAt *time.Time
}

func (e *RateLimitError) Unwrap() error { return e.APIError }

// ServerError is returned for HTTP 500 through 599.
type ServerError struct{ *APIError }

func (e *ServerError) Unwrap() error { return e.APIError }

// NewAPIError constructs an APIError with lowercased headers and only object
// entries retained in Errors.
func NewAPIError(message string, status int, headers map[string][]string, body string, errs []any) *APIError {
	filtered := make([]map[string]any, 0, len(errs))
	for _, item := range errs {
		if entry, ok := item.(map[string]any); ok {
			filtered = append(filtered, entry)
		}
	}
	return &APIError{
		Status:  status,
		Headers: normalizeHeaders(headers),
		Body:    scrubUTF8(body),
		Errors:  filtered,
		Code:    nil,
		Message: scrubUTF8(message),
	}
}

// NewAPIErrorFromResponse builds the mapped typed error for a non-2xx HTTP
// response. The returned concrete type is selected by status.
func NewAPIErrorFromResponse(status int, headers map[string][]string, body []byte) error {
	normalized := normalizeHeaders(headers)
	raw := scrubUTF8(string(body))
	data, _ := parseJSON(raw)
	errs, code, message := extractErrorDetails(data)
	if message == "" {
		message = fmt.Sprintf("HTTP %d", status)
	}
	base := &APIError{
		Status:  status,
		Headers: normalized,
		Body:    raw,
		Errors:  errs,
		Code:    code,
		Message: message,
	}
	switch status {
	case 400:
		return &BadRequestError{APIError: base}
	case 401:
		return &AuthenticationError{APIError: base}
	case 403:
		return &PermissionError{APIError: base}
	case 404:
		return &NotFoundError{APIError: base}
	case 422:
		return &UnprocessableEntityError{APIError: base}
	case 429:
		return newRateLimitError(base)
	default:
		if status >= 500 && status <= 599 {
			return &ServerError{APIError: base}
		}
		return base
	}
}

// NewAPIErrorFromErrorBody builds the UnprocessableEntityError used when a 2xx
// body carries meaningful errors without the expected marker.
func NewAPIErrorFromErrorBody(status int, headers map[string][]string, body []byte) *UnprocessableEntityError {
	normalized := normalizeHeaders(headers)
	raw := scrubUTF8(string(body))
	data, _ := parseJSON(raw)
	errs, code, message := extractErrorDetails(data)
	if message == "" {
		message = fmt.Sprintf("The API returned errors with HTTP %d", status)
	}
	return &UnprocessableEntityError{APIError: &APIError{
		Status:  status,
		Headers: normalized,
		Body:    raw,
		Errors:  errs,
		Code:    code,
		Message: message,
	}}
}

func newRateLimitError(base *APIError) *RateLimitError {
	return &RateLimitError{
		APIError: base,
		Limit:    parseIntegerHeader(base.Headers, "x-ratelimit-limit"),
		ResetAt:  parseResetAtHeader(base.Headers),
	}
}

func normalizeHeaders(headers map[string][]string) map[string][]string {
	normalized := make(map[string][]string, len(headers))
	for key, values := range headers {
		lower := strings.ToLower(key)
		copied := make([]string, len(values))
		copy(copied, values)
		normalized[lower] = append(normalized[lower], copied...)
	}
	return normalized
}

func parseIntegerHeader(headers map[string][]string, name string) *int {
	values := headers[name]
	if len(values) == 0 {
		return nil
	}
	text := strings.TrimSpace(values[0])
	if text == "" {
		return nil
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return nil
	}
	return &value
}

func parseResetAtHeader(headers map[string][]string) *time.Time {
	epoch := parseIntegerHeader(headers, "x-ratelimit-reset")
	if epoch == nil {
		return nil
	}
	reset := time.Unix(int64(*epoch), 0).UTC()
	return &reset
}

func extractErrorDetails(data any) ([]map[string]any, any, string) {
	entries := make([]map[string]any, 0)
	obj, ok := data.(map[string]any)
	if !ok {
		return entries, nil, ""
	}

	var code any
	var message string
	if rawErrors, exists := obj["errors"]; exists {
		switch value := rawErrors.(type) {
		case []any:
			for _, item := range value {
				if entry, ok := item.(map[string]any); ok {
					entries = append(entries, entry)
				}
			}
			if len(entries) > 0 {
				first := entries[0]
				if rawCode, exists := first["code"]; exists {
					if codeText, ok := rawCode.(string); ok {
						code = scrubUTF8(codeText)
					} else {
						code = rawCode
					}
				}
				message = usableErrorString(first["message"])
			} else {
				for _, item := range value {
					if text, ok := item.(string); ok {
						text = scrubUTF8(text)
						if strings.TrimSpace(text) != "" {
							message = text
							break
						}
					}
				}
			}
		case string:
			text := scrubUTF8(value)
			if strings.TrimSpace(text) != "" {
				message = text
			}
		}
	}
	if message == "" {
		message = usableErrorString(obj["message"])
	}
	if message == "" {
		message = usableErrorString(obj["error"])
	}
	return entries, code, message
}

func usableErrorString(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	text = scrubUTF8(text)
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return text
}

func scrubUTF8(text string) string {
	return strings.ToValidUTF8(text, "\uFFFD")
}

func parseJSON(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, errors.New("unexpected trailing JSON value")
		}
		return nil, err
	}
	return value, nil
}

// A proxy can echo Authorization in headers, plain text or nested JSON. Only
// redact errors created by this transport. Successful results are caller data.
func (t *Transport) redactError(err error) {
	var api *APIError
	if !errors.As(err, &api) || t.accessToken == "" {
		return
	}
	redact := func(text string) string { return strings.ReplaceAll(text, t.accessToken, "[REDACTED]") }
	api.Message = redact(api.Message)
	for _, values := range api.Headers {
		for i, value := range values {
			values[i] = redact(value)
		}
	}
	api.Body = redact(api.Body)
	// JSON escaping can hide an echoed token from a literal string search.
	if strings.Contains(api.Body, `\`) {
		if data, err := parseJSON(api.Body); err == nil {
			changed := false
			clean := redactJSON(data, func(text string) string {
				result := redact(text)
				if result != text {
					changed = true
				}
				return result
			})
			if changed {
				if encoded, err := json.Marshal(clean); err == nil {
					api.Body = string(encoded)
				} else {
					api.Body = "[REDACTED]"
				}
			}
		}
	}
	api.Code = redactJSON(api.Code, redact)
	for _, entry := range api.Errors {
		redactJSON(entry, redact)
	}
}

func redactJSON(value any, redact func(string) string) any {
	switch v := value.(type) {
	case string:
		return redact(v)
	case []any:
		for i, item := range v {
			v[i] = redactJSON(item, redact)
		}
	case map[string]any:
		for key, item := range v {
			clean := redact(key)
			if clean != key {
				delete(v, key)
			}
			v[clean] = redactJSON(item, redact)
		}
	}
	return value
}
