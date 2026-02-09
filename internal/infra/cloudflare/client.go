package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const Endpoint = "https://api.cloudflare.com/client/v4/graphql"

type Client struct {
	httpClient *http.Client
	apiToken   string
	accountID  string
}

func NewClient(apiToken, accountID string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		apiToken:   apiToken,
		accountID:  accountID,
	}
}

// GraphQLRequest represents the payload sent to Cloudflare
type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

// Query executes a GraphQL query against Cloudflare API
func (c *Client) Query(ctx context.Context, query string, variables map[string]interface{}, response interface{}) error {
	reqBody := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, Endpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
    defer func() {
        // Ensure the body is drained and closed to allow connection reuse
        _, _ = io.Copy(io.Discard, resp.Body)
        _ = resp.Body.Close()
    }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	// Cloudflare GraphQL API returns 200 OK even for query errors sometimes, containing "errors" field.
	// The caller is responsible for checking the errors in the response struct.
	if err := json.NewDecoder(resp.Body).Decode(response); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}
