package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

func (c *Client) RequestRefresh() {
	resp := c.CreateNewRequest("/auth/refresh", http.MethodPost)
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Panicf("Failed to read token refresh response, err: %v", err)
		return
	}

	var refreshResponse RefreshResponse
	json.Unmarshal(data, &refreshResponse)

	c.SessionToken = refreshResponse.Token
	c.RefreshToken = refreshResponse.RefreshToken

}
