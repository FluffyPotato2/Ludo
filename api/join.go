package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func (c *Client) Join(placeId int) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := fmt.Sprintf(c.ApiURL+"/places/%d/join?ref=ludo", placeId)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		log.Printf("Failed to create request: %v", err)
		return
	}

	resp, err := c.ApiClient.Do(req)
	if err != nil {
		log.Printf("Background request failed: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Request failed with response code: %v", resp.StatusCode)
		return
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response, err: %v", err)
		return
	}

	var joinResponse JoinResponse
	err = json.Unmarshal(data, &joinResponse)
	if err != nil {
		log.Printf("Failed to unmarshal response, err: %v", err)
		return
	}

	deepLink := fmt.Sprintf("luduvo://%s/%s/%d/%s/%s", joinResponse.Token, joinResponse.Address, joinResponse.Port, joinResponse.PublicKey, joinResponse.PurchaseToken)
	c.OpenDeeplink(deepLink)
}
