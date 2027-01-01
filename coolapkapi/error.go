package coolapk

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// APIError is an error returned by the Coolapk API: either an HTTP error
// status, or an application-level status in the response envelope.
type APIError struct {
	Status     int
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" && e.Status != 0 {
		return fmt.Sprintf("coolapk: %s (status %d)", e.Message, e.Status)
	}
	if e.Message != "" {
		return "coolapk: " + e.Message
	}
	if e.Status != 0 {
		return fmt.Sprintf("coolapk: request failed (status %d)", e.Status)
	}
	if e.StatusCode != 0 {
		return fmt.Sprintf("coolapk: HTTP %d: %s", e.StatusCode, "request failed")
	}
	return "coolapk: request failed"
}

// envelope is the shape of every API response.
type envelope struct {
	Data    json.RawMessage `json:"data"`
	Status  json.RawMessage `json:"status"`
	Error   json.RawMessage `json:"error"`
	Message string          `json:"message"`
}

// decodeAPIError turns a non-2xx body, or an envelope carrying an error
// status, into an *APIError. It returns nil when the body is a success
// envelope.
func decodeAPIError(statusCode int, body []byte) *APIError {
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		if statusCode >= 400 {
			return &APIError{StatusCode: statusCode, Message: string(body)}
		}
		return nil
	}
	status := decodeInt(env.Status)
	if status < 0 {
		return &APIError{Status: status, StatusCode: statusCode, Message: env.Message}
	}
	if statusCode >= 400 {
		return &APIError{StatusCode: statusCode, Message: env.Message}
	}
	return nil
}

// parseEnvelope extracts the data field of a response body.
func parseEnvelope(body []byte) (json.RawMessage, error) {
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("coolapk: response has no data field")
	}
	return env.Data, nil
}

// decodeInt reads an int from a JSON number, string, or bool.
func decodeInt(raw json.RawMessage) int {
	if len(raw) == 0 || string(raw) == "null" {
		return 0
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		if v, err := n.Int64(); err == nil {
			return int(v)
		}
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
	}
	return 0
}
