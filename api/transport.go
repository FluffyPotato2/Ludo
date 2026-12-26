package api

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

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

func (a *AuthTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	clonedReq := req.Clone(req.Context())

	clonedReq.Header.Set("Accept-Language", "en-CA,en;q=0.9")
	clonedReq.Header.Set("Accept", "*/*")

	clonedReq.Header.Set("Host", req.Host)
	clonedReq.Header.Set("Origin", a.Client.SiteURL)
	clonedReq.Header.Set("Referer", a.Client.SiteURL)
	clonedReq.Header.Set("Cookie", fmt.Sprintf("sessionToken=%s;", a.Client.SessionToken))
	clonedReq.Header.Set("User-Agent", "ludo")

	resp, err := a.Transport.RoundTrip(clonedReq)
	if err != nil {
		log.Printf("Request failed err: %v", err)
		return nil, err
	}

	return resp, nil
}
