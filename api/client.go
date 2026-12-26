package api

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Client struct {
	SiteURL   string
	ApiURL    string
	ApiClient *http.Client

	App          *application.App
	User         *User
	SessionToken string
	RefreshToken string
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

func (c *Client) CreateNewRequest(url string, method string) *http.Response {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, c.ApiURL+url, nil)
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

func (c *Client) CreateNewRequestWithBody(url string, method string, body io.Reader) *http.Response {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, c.ApiURL+url, body)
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

func NewClient() *Client {
	c := &Client{
		SiteURL:   "https://luduvo.com",
		ApiURL:    "https://api.luduvo.com",
		ApiClient: &http.Client{Timeout: 15 * time.Second},

		App:          &application.App{},
		SessionToken: "sessionToken",
		RefreshToken: "refreshToken",
	}

	c.ApiClient.Transport = &AuthTrip{
		Transport: DefaultTransport(),
		Client:    c,
	}

	return c
}

func NewClientWithTokens(sessionToken string, refreshToken string) *Client {
	c := &Client{
		SiteURL: "https://luduvo.com",
		ApiURL:  "https://api.luduvo.com",

		ApiClient:    &http.Client{Timeout: 15 * time.Second},
		App:          &application.App{},
		User:         &User{},
		SessionToken: sessionToken,
		RefreshToken: refreshToken,
	}

	c.ApiClient.Transport = &AuthTrip{
		Transport: DefaultTransport(),
		Client:    c,
	}

	return c
}
