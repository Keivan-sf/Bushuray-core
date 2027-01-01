package cmd

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	subscriptionTimeout  = 15 * time.Second
	subscriptionMaxBytes = 1 << 20
)

func fetchSubscription(url string, userAgent string) (string, error) {
	req, err := newSubscriptionRequest(url, userAgent)
	if err != nil {
		return "", err
	}

	client := http.Client{Timeout: subscriptionTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected subscription status: %s", resp.Status)
	}

	bodyBytes, err := io.ReadAll(http.MaxBytesReader(nil, resp.Body, subscriptionMaxBytes))
	if err != nil {
		return "", err
	}

	return string(bodyBytes), nil
}

func newSubscriptionRequest(url string, userAgent string) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	if userAgent == "" {
		req.Header["User-Agent"] = nil
	} else {
		req.Header.Set("User-Agent", userAgent)
	}

	return req, nil
}
