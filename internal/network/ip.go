package network

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func GetPublicIP(url string, maxRetries int) (string, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			delay := time.Duration(1<<uint(attempt-1)) * time.Second
			time.Sleep(delay)
		}

		ip, err := fetchIP(url)
		if err == nil {
			return ip, nil
		}
		lastErr = err
	}

	return "", fmt.Errorf("failed to get public IP after %d retries: %w", maxRetries, lastErr)
}

func fetchIP(url string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	ip := strings.TrimSpace(string(body))
	if ip == "" || strings.Contains(ip, "<") {
		return "", fmt.Errorf("invalid IP response: %s", ip)
	}

	return ip, nil
}
