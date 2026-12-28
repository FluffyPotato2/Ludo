package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (c *Client) IsTokenExpired() (bool, time.Time, error) {
	claims := jwt.MapClaims{}

	_, _, err := jwt.NewParser().ParseUnverified(c.SessionToken, claims)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("malformed token: %w", err)
	}

	exp, err := claims.GetExpirationTime()
	if err != nil {
		return false, time.Time{}, fmt.Errorf("invalid exp claim: %w", err)
	}
	if exp == nil {
		return false, time.Time{}, fmt.Errorf("token does not contain an exp claim")
	}
	isExpired := time.Now().After(exp.Time)
	return isExpired, exp.Time, nil
}

func (c *Client) EnsureFreshToken() error {
	c.mu.Lock()

	isExp, _, err := c.IsTokenExpired()
	if err != nil {
		c.mu.Unlock()
		return err
	}
	if !isExp {
		c.mu.Unlock()
		return nil
	}

	// Another goroutine is already refreshing; wait for it.
	if c.refreshCh != nil {
		ch := c.refreshCh
		c.mu.Unlock()
		return <-ch
	}

	// This goroutine owns the refresh.
	ch := make(chan error, 1)
	c.refreshCh = ch
	c.mu.Unlock()

	refreshErr := c.doRefresh()

	c.mu.Lock()
	c.refreshCh = nil
	c.mu.Unlock()

	ch <- refreshErr
	close(ch)
	return refreshErr
}

func (c *Client) doRefresh() error {
	c.mu.Lock()
	refreshToken := c.RefreshToken
	apiURL := c.ApiURL
	c.mu.Unlock()

	payload, err := json.Marshal(&RefreshRequest{
		RefreshToken: refreshToken,
	})
	if err != nil {
		return fmt.Errorf("marshal refresh request: %w", err)
	}

	httpClient := c.PublicClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	req, err := http.NewRequest(http.MethodPost, apiURL+"/auth/refresh", bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("build refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "ludo")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("refresh request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read refresh response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("refresh returned status %d: %s", resp.StatusCode, string(data))
	}

	var refreshResponse RefreshResponse
	if err := json.Unmarshal(data, &refreshResponse); err != nil {
		return fmt.Errorf("decode refresh response: %w", err)
	}

	c.mu.Lock()
	if refreshResponse.Token != "" {
		c.SessionToken = refreshResponse.Token
	}
	if refreshResponse.RefreshToken != "" {
		c.RefreshToken = refreshResponse.RefreshToken
	}
	c.mu.Unlock()

	return nil
}
