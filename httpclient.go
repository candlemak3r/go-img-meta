package main

import (
	"net/http"
	"time"
)

const userAgent = "Mozilla/5.0 (compatible; go-img-meta/1.0)"

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

func httpGet(url string) (*http.Response, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	return httpClient.Do(req)
}
