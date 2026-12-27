package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

func (c *Client) Login(cfToken string, user string, password string, rememberMe bool) {
	creds := &LoginRequest{
		Identifier:   user,
		Password:     password,
		RememberMe:   rememberMe,
		CaptchaToken: cfToken,
	}

	payload, err := json.Marshal(creds)
	if err != nil {
		log.Printf("Failed to marshal login request, err: %v", err)
		return
	}

	resp := c.CreateNewRequestWithBody("/auth/login", http.MethodPost, bytes.NewBuffer(payload))
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read login response, err: %v", err)
	}

	var response LoginMfaResponse
	json.Unmarshal(data, &response)

	if response.MfaRequired {
		c.App.Event.Emit("mfa", response)
	} else {
		var loggedin LoginSuccessful
		json.Unmarshal(data, &loggedin)

		c.SessionToken = loggedin.Token
		c.RefreshToken = loggedin.RefreshToken
		c.User = &loggedin.User

		c.App.Event.Emit("logged-in", true)
	}
}

func (c *Client) SetTokens(sessionToken string, refreshToken string) {
	c.SessionToken = sessionToken
	c.RefreshToken = refreshToken

	c.App.Event.Emit("logged-in", true)
}
