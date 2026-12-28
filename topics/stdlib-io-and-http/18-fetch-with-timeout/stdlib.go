//go:build !solution

package exercise

import (
	"context"
)

// FetchBody sends a GET request to url and returns the response body as a string.
// The request is cancelled when ctx is done. It uses a client with a 2 second
// timeout. A response whose status is not 2xx is an error, and the error includes
// the status code.
func FetchBody(ctx context.Context, url string) (string, error) {
	// TODO: implement
	return "", nil
}
