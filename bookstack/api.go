package bookstack

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	apiURL      string
	tokenID     string
	tokenSecret string
	httpClient  *http.Client
}

func NewClient(baseURL, tokenID, tokenSecret string) *Client {
	return &Client{
		apiURL:      strings.TrimRight(baseURL, "/") + "/api/",
		tokenID:     tokenID,
		tokenSecret: tokenSecret,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
	}
}

// HTTPError identifies a failed API request without exposing the response body.
type HTTPError struct {
	Path       string
	StatusCode int
}

func (err *HTTPError) Error() string {
	return fmt.Sprintf("BookStack GET %s: HTTP %d %s", err.Path, err.StatusCode, http.StatusText(err.StatusCode))
}

func (client *Client) get(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, client.apiURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("create BookStack request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Token %s:%s", client.tokenID, client.tokenSecret))

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, requestError(ctx, path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &HTTPError{Path: path, StatusCode: resp.StatusCode}
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, requestError(ctx, path, err)
	}
	return data, nil
}

func requestError(ctx context.Context, path string, err error) error {
	// bazil.org/fuse checks for context.Canceled by equality on interrupt.
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("BookStack GET %s: %w", path, err)
}

func (client *Client) getJSON(ctx context.Context, path string, result any) error {
	data, err := client.get(ctx, path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode BookStack %s: %w", path, err)
	}
	return nil
}
