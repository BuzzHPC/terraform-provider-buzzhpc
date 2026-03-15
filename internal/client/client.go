package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// ErrNotFound is returned when the API responds with 404.
var ErrNotFound = errors.New("resource not found")

// ProviderData is passed from the provider Configure method to all resources
// and data sources via ResourceData / DataSourceData.
type ProviderData struct {
	Client         *Client
	DefaultProject string
}

const (
	defaultPageLimit = 100
	maxRetries       = 3
)

// Client is the BuzzHPC HTTP API client.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// New creates a new Client.
func New(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Get performs a GET request and unmarshals the response into result.
func (c *Client) Get(ctx context.Context, path string, result any) error {
	return c.doWithRetry(ctx, http.MethodGet, path, nil, result, nil)
}

// Post performs a POST request. Set failOnExists=true during resource creation.
func (c *Client) Post(ctx context.Context, path string, body, result any, failOnExists bool) error {
	params := url.Values{}
	if failOnExists {
		params.Set("fail-on-exists", "true")
	}
	return c.doWithRetry(ctx, http.MethodPost, path, body, result, params)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string) error {
	err := c.doWithRetry(ctx, http.MethodDelete, path, nil, nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil // treat already-deleted as success
	}
	return err
}

// GetList fetches all pages from a list endpoint and returns every item.
func (c *Client) GetList(ctx context.Context, path string) ([]json.RawMessage, error) {
	var allItems []json.RawMessage
	offset := 0

	for {
		params := url.Values{}
		params.Set("limit", strconv.Itoa(defaultPageLimit))
		params.Set("offset", strconv.Itoa(offset))

		fullPath := path + "?" + params.Encode()
		var page ListResponse
		if err := c.Get(ctx, fullPath, &page); err != nil {
			return nil, err
		}

		allItems = append(allItems, page.Items...)

		if int64(offset+defaultPageLimit) >= page.Metadata.Count {
			break
		}
		offset += defaultPageLimit
	}
	return allItems, nil
}

func (c *Client) doWithRetry(ctx context.Context, method, path string, body, result any, params url.Values) error {
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 2 * time.Second):
			}
		}

		err := c.do(ctx, method, path, body, result, params)
		if err == nil {
			return nil
		}

		// Retry on 502/503 transient errors
		var apiErr *APIError
		if errors.As(err, &apiErr) && (apiErr.Code == 502 || apiErr.Code == 503) {
			lastErr = err
			tflog.Warn(ctx, "Transient error, retrying", map[string]any{
				"attempt": attempt + 1,
				"error":   err.Error(),
			})
			continue
		}

		return err
	}
	return lastErr
}

func (c *Client) do(ctx context.Context, method, path string, body, result any, params url.Values) error {
	fullURL := c.BaseURL + path
	if params != nil && len(params) > 0 {
		if p := params.Encode(); p != "" {
			fullURL += "?" + p
		}
	}

	tflog.Debug(ctx, "BuzzHPC API request", map[string]any{
		"method": method,
		"url":    fullURL,
	})

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
		tflog.Trace(ctx, "Request body", map[string]any{"body": string(b)})
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("X-API-KEY", c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	tflog.Debug(ctx, "BuzzHPC API response", map[string]any{
		"status": resp.StatusCode,
	})
	tflog.Trace(ctx, "Response body", map[string]any{"body": string(respBytes)})

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode >= 400 {
		// Check for not-found pattern in body before building the error.
		var errBody struct {
			Code     int    `json:"code"`
			External string `json:"external"`
			Internal string `json:"internal"`
			Message  string `json:"message"`
		}
		if json.Unmarshal(respBytes, &errBody) == nil {
			msg := errBody.Internal
			if msg == "" {
				msg = errBody.Message
			}
			if msg == "" {
				msg = errBody.External
			}
			if strings.Contains(strings.ToLower(msg), "not found") {
				return ErrNotFound
			}
		}

		var apiErr APIError
		apiErr.Code = resp.StatusCode
		if jsonErr := json.Unmarshal(respBytes, &apiErr); jsonErr != nil {
			apiErr.Message = string(respBytes)
		}
		// If the body's "code" field overwrote our HTTP status, restore it
		// and extract the message from internal/external fields.
		if apiErr.Message == "" {
			if errBody.Internal != "" {
				apiErr.Message = errBody.Internal
			} else if errBody.External != "" {
				apiErr.Message = errBody.External
			} else {
				apiErr.Message = string(respBytes)
			}
		}
		apiErr.Code = resp.StatusCode
		return &apiErr
	}

	// The BuzzHPC API sometimes returns HTTP 200 with an error payload.
	// Detect this by checking for a non-zero "code" field alongside an
	// "external" or "internal" error field.
	if len(respBytes) > 0 {
		var maybeErr struct {
			Code     int    `json:"code"`
			External string `json:"external"`
			Internal string `json:"internal"`
		}
		if jsonErr := json.Unmarshal(respBytes, &maybeErr); jsonErr == nil {
			if maybeErr.Code != 0 && (maybeErr.External != "" || maybeErr.Internal != "") {
				msg := maybeErr.External
				if maybeErr.Internal != "" {
					msg = maybeErr.Internal
				}
				// Treat "not found" messages as ErrNotFound so resources can be removed from state.
				if strings.Contains(strings.ToLower(msg), "not found") {
					return ErrNotFound
				}
				return &APIError{Code: maybeErr.Code, Message: msg}
			}
		}
	}

	if result != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, result); err != nil {
			return fmt.Errorf("unmarshaling response: %w", err)
		}
	}

	return nil
}
