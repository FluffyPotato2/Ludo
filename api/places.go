package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func (c *Client) GetPlaces() *GetPlacesResponse {
	resp := c.CreateNewRequest("/places?q=", http.MethodGet)
	if resp == nil {
		return nil
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response, err: %v", err)
		return nil
	}

	var places GetPlacesResponse
	json.Unmarshal(data, &places)

	log.Print(places)
	return &places
}

func (c *Client) JoinPlace(placeId int) {
	resp := c.CreateNewRequest(fmt.Sprintf("/places/%d/join?ref=ludo", placeId), http.MethodPost)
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
