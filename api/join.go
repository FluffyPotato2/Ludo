package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
)

func (c *Client) Join(placeId int) {
	resp := c.CreateNewRequest(fmt.Sprintf("/places/%d/join?ref=ludo", placeId))
	defer resp.Body.Close()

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
