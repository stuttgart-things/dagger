package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dagger/gitlab/internal/dagger"
)

// client calls the REST API of one GitLab instance.
type client struct {
	baseURL string
	token   string
	http    *http.Client
}

func newClient(ctx context.Context, server string, token *dagger.Secret) (*client, error) {
	tok, err := token.Plaintext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read secret: %w", err)
	}

	return &client{
		baseURL: "https://" + server + "/api/v4/",
		token:   tok,
		http:    &http.Client{Timeout: time.Minute},
	}, nil
}

// do sends a request and returns the body and headers of a 2xx response.
func (c *client) do(ctx context.Context, method, path string, payload any) ([]byte, http.Header, error) {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal payload: %w", err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("PRIVATE-TOKEN", c.token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, nil, fmt.Errorf("unexpected status: %d - %s", resp.StatusCode, data)
	}

	return data, resp.Header, nil
}

// list returns the items of all pages of a collection.
func (c *client) list(ctx context.Context, path string, query url.Values) ([]json.RawMessage, error) {
	if query == nil {
		query = url.Values{}
	}
	query.Set("per_page", "100")

	items := []json.RawMessage{}
	for page := "1"; page != ""; {
		query.Set("page", page)

		data, header, err := c.do(ctx, http.MethodGet, path+"?"+query.Encode(), nil)
		if err != nil {
			return nil, err
		}

		var part []json.RawMessage
		if err := json.Unmarshal(data, &part); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
		items = append(items, part...)
		page = header.Get("X-Next-Page")
	}

	return items, nil
}

// listJSON returns the items of all pages as one JSON array.
func (c *client) listJSON(ctx context.Context, path string, query url.Values) (string, error) {
	items, err := c.list(ctx, path, query)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}

	return string(data), nil
}

// escapePath escapes a project or group for use in an API path. It accepts an
// ID, a path (group/project) and a path that is already escaped.
func escapePath(path string) string {
	if strings.Contains(strings.ToUpper(path), "%2F") {
		return path
	}
	return url.PathEscape(path)
}
