package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Webhook struct {
	url string
}

func NewWebhook(url string) *Webhook {
	return &Webhook{url: url}
}

func (w *Webhook) Name() string {
	return "webhook"
}

func (w *Webhook) Send(message string) error {
	payload := map[string]interface{}{
		"text":      message,
		"timestamp": time.Now().Format(time.RFC3339),
		"source":    "update-my-public-ip",
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(w.url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
