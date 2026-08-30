package cloudflare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"update-my-public-ip/internal/config"
)

type dnsRequest struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	Proxied bool   `json:"proxied"`
	Comment string `json:"comment"`
}

type cfResponse struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

func UpdateDNSRecord(cfg config.Config, record config.DNSRecord, ip string) error {
	var lastErr error

	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := time.Duration(1<<uint(attempt-1)) * time.Second
			time.Sleep(delay)
		}

		err := doUpdate(cfg, record, ip)
		if err == nil {
			return nil
		}
		lastErr = err
	}

	return fmt.Errorf("failed to update DNS after %d retries: %w", cfg.MaxRetries, lastErr)
}

func doUpdate(cfg config.Config, record config.DNSRecord, ip string) error {
	apiURL := fmt.Sprintf(
		"https://api.cloudflare.com/client/v4/zones/%s/dns_records/%s",
		cfg.ZoneID, record.ID,
	)

	data := dnsRequest{
		Name:    record.Name,
		Type:    "A",
		Content: ip,
		TTL:     3600,
		Proxied: record.Proxied,
		Comment: "DDNS Go v1.0",
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		var cfResp cfResponse
		if json.Unmarshal(body, &cfResp) == nil && len(cfResp.Errors) > 0 {
			return fmt.Errorf("status %d: %s", resp.StatusCode, cfResp.Errors[0].Message)
		}
		return fmt.Errorf("status %d", resp.StatusCode)
	}

	return nil
}
