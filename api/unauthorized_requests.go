package api

import (
	"context"
	"io"
	"log"
	"net/http"
	"time"
)

func (c *Client) CreateNewUnauthorizedRequest(url string, method string) *http.Response {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, c.ApiURL+url, nil)
	if err != nil {
		log.Printf("Failed to create request: %v", err)
		return nil
	}

	resp, err := c.PublicClient.Do(req)
	if err != nil {
		log.Printf("Background request failed: %v", err)
		return nil
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("Request failed with response code: %v", resp.StatusCode)
		return nil
	}

	return resp
}

func (c *Client) CreateNewUnauthorizedRequestWithBody(url string, method string, body io.Reader) *http.Response {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, c.ApiURL+url, body)
	if err != nil {
		log.Printf("Failed to create request: %v", err)
		return nil
	}

	resp, err := c.PublicClient.Do(req)
	if err != nil {
		log.Printf("Background request failed: %v", err)
		return nil
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("Request failed with response code: %v", resp.StatusCode)
		return nil
	}

	return resp
}
