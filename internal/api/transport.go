package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Request represents a platform-agnostic HTTP request executed through ForgeShellBridge.authorizedFetch.
type Request struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    []byte
}

// Response represents a platform-agnostic HTTP response returned by a Transport adapter.
type Response struct {
	Status int
	Body   []byte
}

// Transport is the outbound port implemented by the WASM bridge (and fakes in unit tests).
type Transport interface {
	Do(ctx context.Context, req Request) (Response, error)
}

// APIError mirrors the Rivendell Forge ErrorResponse schema ({code, message, request_id}).
type APIError struct {
	Status    int    `json:"-"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

func (e *APIError) Error() string {
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = fmt.Sprintf("request failed (HTTP %d)", e.Status)
	}
	if e.RequestID != "" {
		return fmt.Sprintf("%s (ref: %s)", msg, e.RequestID)
	}
	return msg
}

// ParseAPIError extracts a structured APIError from a non-2xx HTTP response body.
func ParseAPIError(status int, body []byte, fallback string) *APIError {
	apiErr := &APIError{Status: status}
	if len(body) > 0 {
		_ = json.Unmarshal(body, apiErr)
	}
	if strings.TrimSpace(apiErr.Message) == "" {
		trimmed := strings.TrimSpace(string(body))
		if trimmed != "" && !strings.HasPrefix(trimmed, "<") && len(trimmed) <= 240 {
			apiErr.Message = trimmed
		} else if fallback != "" {
			apiErr.Message = fallback
		} else {
			apiErr.Message = fmt.Sprintf("HTTP %d", status)
		}
	}
	if strings.TrimSpace(apiErr.Code) == "" {
		apiErr.Code = fmt.Sprintf("http_%d", status)
	}
	return apiErr
}
