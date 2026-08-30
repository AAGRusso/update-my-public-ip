package network

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetPublicIPSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("192.168.1.100"))
	}))
	defer server.Close()

	ip, err := GetPublicIP(server.URL, 0)
	if err != nil {
		t.Fatalf("GetPublicIP failed: %v", err)
	}
	if ip != "192.168.1.100" {
		t.Errorf("ip = %q, want %q", ip, "192.168.1.100")
	}
}

func TestGetPublicIPWithRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Write([]byte("10.0.0.1"))
	}))
	defer server.Close()

	ip, err := GetPublicIP(server.URL, 3)
	if err != nil {
		t.Fatalf("GetPublicIP failed: %v", err)
	}
	if ip != "10.0.0.1" {
		t.Errorf("ip = %q, want %q", ip, "10.0.0.1")
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3", attempts)
	}
}

func TestGetPublicIPEmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(""))
	}))
	defer server.Close()

	_, err := GetPublicIP(server.URL, 0)
	if err == nil {
		t.Error("expected error for empty response")
	}
}

func TestGetPublicIPHTMLResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html><body>Error</body></html>"))
	}))
	defer server.Close()

	_, err := GetPublicIP(server.URL, 0)
	if err == nil {
		t.Error("expected error for HTML response")
	}
}
