package caido

import (
	"encoding/json"
	"time"
)

// Timestamp is a custom type for handling Unix millisecond timestamps
type Timestamp time.Time

// UnmarshalJSON handles both Unix milliseconds (int) and RFC3339 strings
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	// Try as integer (Unix milliseconds)
	var ms int64
	if err := json.Unmarshal(data, &ms); err == nil {
		*t = Timestamp(time.UnixMilli(ms))
		return nil
	}

	// Try as string (RFC3339)
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		parsed, err := time.Parse(time.RFC3339, str)
		if err != nil {
			return err
		}
		*t = Timestamp(parsed)
		return nil
	}

	return nil
}

// Time returns the underlying time.Time
func (t Timestamp) Time() time.Time {
	return time.Time(t)
}

// Request represents a proxied HTTP request
type Request struct {
	ID        string    `json:"id"`
	Method    string    `json:"method"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	Path      string    `json:"path"`
	Query     string    `json:"query"`
	IsTLS     bool      `json:"isTls"`
	Raw       string    `json:"raw"`
	Response  *Response `json:"response"`
	CreatedAt Timestamp `json:"createdAt"`
}

// Response represents an HTTP response
type Response struct {
	StatusCode    int    `json:"statusCode"`
	Raw           string `json:"raw"`
	RoundtripTime int    `json:"roundtripTime"` // in milliseconds
}

// RequestSummary is a minimal representation of a request for list views
type RequestSummary struct {
	ID         string `json:"id"`
	Method     string `json:"method"`
	Host       string `json:"host"`
	Path       string `json:"path"`
	StatusCode int    `json:"statusCode,omitempty"`
}

// PageInfo contains pagination information
type PageInfo struct {
	HasNextPage     bool   `json:"hasNextPage"`
	HasPreviousPage bool   `json:"hasPreviousPage"`
	StartCursor     string `json:"startCursor"`
	EndCursor       string `json:"endCursor"`
}

// RequestsConnection is the paginated result of requests query
type RequestsConnection struct {
	Edges    []RequestEdge `json:"edges"`
	PageInfo PageInfo      `json:"pageInfo"`
}

// RequestEdge is a single edge in the requests connection
type RequestEdge struct {
	Cursor string  `json:"cursor"`
	Node   Request `json:"node"`
}

// AuthenticationRequest is the response from startAuthenticationFlow
type AuthenticationRequest struct {
	ID              string    `json:"id"`
	UserCode        string    `json:"userCode"`
	VerificationURL string    `json:"verificationUrl"`
	ExpiresAt       time.Time `json:"expiresAt"`
}

// AuthenticationToken contains the access and refresh tokens
type AuthenticationToken struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
}
