//go:build solution

package exercise

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// FetchBody sends a GET request to url and returns the response body as a string.
// The request is cancelled when ctx is done. It uses a client with a 2 second
// timeout. A response whose status is not 2xx is an error, and the error includes
// the status code.
func FetchBody(ctx context.Context, url string) (string, error) {
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}
