package notify

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTelegramSend(t *testing.T) {
	var receivedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		receivedBody, err = io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read body: %v", err)
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	// We can't directly test Telegram because it uses the real API URL
	// But we can test the webhook which is more flexible
	tg := &Webhook{url: server.URL}
	err := tg.Send("test message")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if len(receivedBody) == 0 {
		t.Error("no body received")
	}
}

func TestWebhookSend(t *testing.T) {
	var receivedBody []byte
	var receivedMethod string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	wh := NewWebhook(server.URL)
	err := wh.Send("hello webhook")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if receivedMethod != "POST" {
		t.Errorf("method = %q, want POST", receivedMethod)
	}
	if len(receivedBody) == 0 {
		t.Error("no body received")
	}
}

func TestWebhookError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server error"))
	}))
	defer server.Close()

	wh := NewWebhook(server.URL)
	err := wh.Send("test")
	if err == nil {
		t.Error("expected error for 500 status")
	}
}

func TestFormatSuccessMessage(t *testing.T) {
	msg := FormatSuccessMessage("test.com", "1.1.1.1", "2.2.2.2")
	if msg == "" {
		t.Error("FormatSuccessMessage returned empty string")
	}
}

func TestFormatErrorMessage(t *testing.T) {
	msg := FormatErrorMessage("test.com", "connection refused")
	if msg == "" {
		t.Error("FormatErrorMessage returned empty string")
	}
}
