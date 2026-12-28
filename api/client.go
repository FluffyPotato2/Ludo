package api

import (
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Client struct {
	SiteURL      string
	ApiURL       string
	PublicClient *http.Client
	ApiClient    *http.Client

	App          *application.App
	User         *User
	SessionToken string
	RefreshToken string

	mu        sync.Mutex
	refreshCh chan error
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

func NewClient() *Client {
	c := &Client{
		SiteURL:      "https://luduvo.com",
		ApiURL:       "https://api.luduvo.com",
		PublicClient: &http.Client{Timeout: 15 * time.Second},
		ApiClient:    &http.Client{Timeout: 15 * time.Second},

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
