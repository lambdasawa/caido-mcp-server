package caido

import (
	"context"
	"fmt"
	"net/http"

	"github.com/machinebox/graphql"
)

// Client is a GraphQL client for Caido
type Client struct {
	client   *graphql.Client
	endpoint string
	token    string
}

// NewClient creates a new Caido GraphQL client
func NewClient(endpoint string) *Client {
	graphqlEndpoint := endpoint + "/graphql"
	return &Client{
		client:   graphql.NewClient(graphqlEndpoint),
		endpoint: endpoint,
	}
}

// SetToken sets the authentication token
func (c *Client) SetToken(token string) {
	c.token = token
}

// doRequest executes a GraphQL request with authentication
func (c *Client) doRequest(ctx context.Context, req *graphql.Request, resp interface{}) error {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	return c.client.Run(ctx, req, resp)
}

// ListRequestsOptions contains options for listing requests
type ListRequestsOptions struct {
	First  int
	After  string
	Filter string // HTTPQL filter
}

// ListRequestsResult is the response from listing requests
type ListRequestsResult struct {
	Requests struct {
		Edges    []RequestEdge `json:"edges"`
		PageInfo PageInfo      `json:"pageInfo"`
	} `json:"requests"`
}

// ListRequests fetches a list of proxied requests
func (c *Client) ListRequests(ctx context.Context, opts ListRequestsOptions) (*ListRequestsResult, error) {
	req := graphql.NewRequest(RequestsQuery)

	if opts.First > 0 {
		req.Var("first", opts.First)
	} else {
		req.Var("first", 20) // default
	}

	if opts.After != "" {
		req.Var("after", opts.After)
	}

	if opts.Filter != "" {
		req.Var("filter", opts.Filter)
	}

	var resp ListRequestsResult
	if err := c.doRequest(ctx, req, &resp); err != nil {
		return nil, fmt.Errorf("failed to list requests: %w", err)
	}

	return &resp, nil
}

// GetRequestResult is the response from getting a single request
type GetRequestResult struct {
	Request *Request `json:"request"`
}

// GetRequest fetches a single request by ID
func (c *Client) GetRequest(ctx context.Context, id string) (*Request, error) {
	req := graphql.NewRequest(RequestQuery)
	req.Var("id", id)

	var resp GetRequestResult
	if err := c.doRequest(ctx, req, &resp); err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}

	if resp.Request == nil {
		return nil, fmt.Errorf("request not found: %s", id)
	}

	return resp.Request, nil
}

// StartAuthenticationFlowResult is the response from starting auth flow
type StartAuthenticationFlowResult struct {
	StartAuthenticationFlow struct {
		Request *AuthenticationRequest `json:"request"`
		Error   *struct {
			Typename string `json:"__typename"`
		} `json:"error"`
	} `json:"startAuthenticationFlow"`
}

// StartAuthenticationFlow initiates the OAuth authentication flow
func (c *Client) StartAuthenticationFlow(ctx context.Context) (*AuthenticationRequest, error) {
	req := graphql.NewRequest(StartAuthenticationFlowMutation)

	var resp StartAuthenticationFlowResult
	if err := c.doRequest(ctx, req, &resp); err != nil {
		return nil, fmt.Errorf("failed to start authentication flow: %w", err)
	}

	if resp.StartAuthenticationFlow.Error != nil {
		return nil, fmt.Errorf("authentication error: %s", resp.StartAuthenticationFlow.Error.Typename)
	}

	return resp.StartAuthenticationFlow.Request, nil
}

// RefreshTokenResult is the response from refreshing the token
type RefreshTokenResult struct {
	RefreshAuthenticationToken struct {
		Token *AuthenticationToken `json:"token"`
		Error *struct {
			Typename string `json:"__typename"`
		} `json:"error"`
	} `json:"refreshAuthenticationToken"`
}

// RefreshToken refreshes the access token using the refresh token
func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*AuthenticationToken, error) {
	req := graphql.NewRequest(RefreshAuthenticationTokenMutation)
	req.Var("refreshToken", refreshToken)

	var resp RefreshTokenResult
	if err := c.doRequest(ctx, req, &resp); err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	if resp.RefreshAuthenticationToken.Error != nil {
		return nil, fmt.Errorf("refresh error: %s", resp.RefreshAuthenticationToken.Error.Typename)
	}

	return resp.RefreshAuthenticationToken.Token, nil
}

// WebSocketEndpoint returns the WebSocket endpoint for subscriptions
func (c *Client) WebSocketEndpoint() string {
	// Convert http(s) to ws(s) and use /ws/graphql path
	endpoint := c.endpoint
	if len(endpoint) > 5 && endpoint[:5] == "https" {
		return "wss" + endpoint[5:] + "/ws/graphql"
	}
	return "ws" + endpoint[4:] + "/ws/graphql"
}

// HTTPClient returns the HTTP client for custom requests
func (c *Client) HTTPClient() *http.Client {
	return http.DefaultClient
}
