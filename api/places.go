package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func (c *Client) GetPlaces(sort string, limit int, offset int) (*GetPlacesResponse, int) {
	resp := c.CreateNewRequest(fmt.Sprintf("/places?sort=%s&limit=%d&offset=%d", sort, limit, offset), http.MethodGet)
	if resp == nil {
		return nil, 0
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response, err: %v", err)
		return nil, resp.StatusCode
	}

	var places GetPlacesResponse
	json.Unmarshal(data, &places)

	return &places, resp.StatusCode
}

func (c *Client) GetPlace(placeId int) (*Place, int) {
	resp := c.CreateNewRequest(fmt.Sprintf("/places/%d", placeId), http.MethodGet)
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response, err: %v", err)
		return nil, resp.StatusCode
	}

	var place Place
	json.Unmarshal(data, &place)

	return &place, resp.StatusCode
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
