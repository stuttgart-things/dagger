package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The server answers 409 for every conflict, but only this one is gone with
// the next attempt. Nothing was saved then.
const concurrentChange = "changed concurrently"

const maxAttempts = 5

// statusError is an answer of the server other than success.
type statusError struct {
	code int
	body string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("unexpected status: %d - %s", e.code, strings.TrimSpace(e.body))
}

// request calls the API and returns the answer. The path elements after
// /api/v1 are escaped.
func (c *Clusterbook) request(ctx context.Context, method, server string, payload any, path ...string) (string, error) {
	address := baseURL(server) + "/api/v1"
	for _, element := range path {
		// An empty one would hit another endpoint
		if element == "" {
			return "", errors.New("network key, cluster name and IP must not be empty")
		}
		address += "/" + url.PathEscape(element)
	}

	var body []byte
	if payload != nil {
		var err error
		if body, err = json.Marshal(payload); err != nil {
			return "", err
		}
	}

	for attempt := 1; ; attempt++ {
		answer, err := c.send(ctx, method, address, body)
		if err == nil {
			return answer, dnsError(answer)
		}
		var status *statusError
		if !errors.As(err, &status) || !strings.Contains(status.body, concurrentChange) || attempt == maxAttempts {
			return "", err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(attempt) * 200 * time.Millisecond):
		}
	}
}

func (c *Clusterbook) send(ctx context.Context, method, address string, body []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := http.DefaultClient
	if c.Insecure {
		client = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // #nosec G402 -- opt-in, internal CA
		}}
	}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()

	answer, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		return "", &statusError{code: res.StatusCode, body: string(answer)}
	}
	return string(answer), nil
}

// dnsError returns the DNS failure in an answer. The server saves the address
// first and answers 200 even if the DNS record failed afterwards.
func dnsError(answer string) error {
	var result struct {
		DNS   string `json:"dns"`
		Error string `json:"dns_error"`
	}
	// Lists have no DNS result
	if json.Unmarshal([]byte(answer), &result) != nil || result.DNS != "failed" {
		return nil
	}
	return fmt.Errorf("the address is saved, but its DNS record failed: %s", result.Error)
}

// baseURL turns a server argument into a URL prefix. Without a scheme it is
// http, anything else is used as it is.
func baseURL(server string) string {
	server = strings.TrimSuffix(server, "/")
	if strings.HasPrefix(server, "http://") || strings.HasPrefix(server, "https://") {
		return server
	}
	return "http://" + server
}
