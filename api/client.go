package api

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

type Client struct {
	SiteURL   string
	ApiURL    string
	ApiClient *http.Client

	UserAgent    string
	SessionToken string
	RefreshToken string
}

type AuthTrip struct {
	Transport *http.Transport
	Client    *Client
}

func DefaultTransport() *http.Transport {
	return &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		MaxConnsPerHost:     100,
		IdleConnTimeout:     90 * time.Second,

		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,

		ForceAttemptHTTP2: true,
	}
}

func (c *Client) OpenDeeplink(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	return cmd.Start()
}

func (a *AuthTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	if a.Client.UserAgent == "" {
		return nil, nil
	}

	clonedReq := req.Clone(req.Context())

	clonedReq.Header.Set("Accept-Language", "en-CA,en;q=0.9")
	clonedReq.Header.Set("Accept", "*/*")

	clonedReq.Header.Set("Host", req.Host)
	clonedReq.Header.Set("Origin", a.Client.SiteURL)
	clonedReq.Header.Set("Referer", a.Client.SiteURL)
	clonedReq.Header.Set("Cookie", fmt.Sprintf("sessionToken=%s;", a.Client.SessionToken))
	clonedReq.Header.Set("User-Agent", a.Client.UserAgent)

	resp, err := a.Transport.RoundTrip(clonedReq)
	if err != nil {
		log.Printf("Request failed err: %v", err)
		return nil, err
	}

	return resp, nil
}

func (c *Client) CreateNewRequest(url string) *http.Response {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.ApiURL+url, nil)
	if err != nil {
		log.Printf("Failed to create request: %v", err)
		return nil
	}

	resp, err := c.ApiClient.Do(req)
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

func NewClient(sessionToken string, refreshToken string) *Client {
	c := &Client{
		SiteURL:   "https://luduvo.com",
		ApiURL:    "https://api.luduvo.com",
		ApiClient: &http.Client{Timeout: 15 * time.Second},

		UserAgent:    "Ludo",
		SessionToken: sessionToken,
		RefreshToken: refreshToken,
	}

	c.ApiClient.Transport = &AuthTrip{
		Transport: DefaultTransport(),
		Client:    c,
	}

	return c
}
