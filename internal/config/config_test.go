package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromFile(t *testing.T) {
	content := `Debug=true
APIToken="test_token_12345"
ZoneID="test_zone_id"
Record1_ID="record_123"
Record1_Name="test.example.com"
Record1_Proxied=false
IPServiceURL="https://api.ipify.org"
Interval=10
MaxRetries=5
IPFileName="test_ip.txt"
LogFileName="test_log.txt"
NotifyTelegram=true
TelegramBotToken="bot_token"
TelegramChatID="12345"
NotifyWebhook=true
WebhookURL="https://hooks.example.com/test"
`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.conf")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadFromFile(configPath)
	if err != nil {
		t.Fatalf("loadFromFile failed: %v", err)
	}

	if cfg.APIToken != "test_token_12345" {
		t.Errorf("APIToken = %q, want %q", cfg.APIToken, "test_token_12345")
	}
	if !cfg.Debug {
		t.Error("Debug should be true")
	}
	if cfg.ZoneID != "test_zone_id" {
		t.Errorf("ZoneID = %q, want %q", cfg.ZoneID, "test_zone_id")
	}
	if cfg.Interval != 10 {
		t.Errorf("Interval = %d, want %d", cfg.Interval, 10)
	}
	if cfg.MaxRetries != 5 {
		t.Errorf("MaxRetries = %d, want %d", cfg.MaxRetries, 5)
	}
	if cfg.IPFileName != "test_ip.txt" {
		t.Errorf("IPFileName = %q, want %q", cfg.IPFileName, "test_ip.txt")
	}
	if cfg.LogFileName != "test_log.txt" {
		t.Errorf("LogFileName = %q, want %q", cfg.LogFileName, "test_log.txt")
	}
	if !cfg.NotifyTelegram {
		t.Error("NotifyTelegram should be true")
	}
	if cfg.TelegramBotToken != "bot_token" {
		t.Errorf("TelegramBotToken = %q, want %q", cfg.TelegramBotToken, "bot_token")
	}
	if cfg.TelegramChatID != "12345" {
		t.Errorf("TelegramChatID = %q, want %q", cfg.TelegramChatID, "12345")
	}
	if !cfg.NotifyWebhook {
		t.Error("NotifyWebhook should be true")
	}
	if cfg.WebhookURL != "https://hooks.example.com/test" {
		t.Errorf("WebhookURL = %q, want %q", cfg.WebhookURL, "https://hooks.example.com/test")
	}
	if len(cfg.Records) != 1 {
		t.Fatalf("Records len = %d, want 1", len(cfg.Records))
	}
	if cfg.Records[0].ID != "record_123" {
		t.Errorf("Records[0].ID = %q, want %q", cfg.Records[0].ID, "record_123")
	}
	if cfg.Records[0].Name != "test.example.com" {
		t.Errorf("Records[0].Name = %q, want %q", cfg.Records[0].Name, "test.example.com")
	}
	if cfg.Records[0].Proxied {
		t.Error("Records[0].Proxied should be false")
	}
}

func TestLoadFromFileMultipleRecords(t *testing.T) {
	content := `APIToken="token"
ZoneID="zone"
Record1_ID="id1"
Record1_Name="a.example.com"
Record1_Proxied=false
Record2_ID="id2"
Record2_Name="b.example.com"
Record2_Proxied=true
`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.conf")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadFromFile(configPath)
	if err != nil {
		t.Fatalf("loadFromFile failed: %v", err)
	}

	if len(cfg.Records) != 2 {
		t.Fatalf("Records len = %d, want 2", len(cfg.Records))
	}
	if cfg.Records[0].Name != "a.example.com" {
		t.Errorf("Records[0].Name = %q, want %q", cfg.Records[0].Name, "a.example.com")
	}
	if cfg.Records[1].Name != "b.example.com" {
		t.Errorf("Records[1].Name = %q, want %q", cfg.Records[1].Name, "b.example.com")
	}
	if !cfg.Records[1].Proxied {
		t.Error("Records[1].Proxied should be true")
	}
}

func TestLoadFromFileWithInlineComment(t *testing.T) {
	content := `APIToken="token"
ZoneID="zone"
LogFileName="log.txt" // this is a comment
Record1_ID="id1"
Record1_Name="a.example.com"
`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.conf")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadFromFile(configPath)
	if err != nil {
		t.Fatalf("loadFromFile failed: %v", err)
	}

	if cfg.LogFileName != "log.txt" {
		t.Errorf("LogFileName = %q, want %q (inline comment should be stripped)", cfg.LogFileName, "log.txt")
	}
}

func TestLoadFromFileWithQuotes(t *testing.T) {
	content := `APIToken="quoted_token"
ZoneID="quoted_zone"
Record1_ID="quoted_id"
Record1_Name="quoted.example.com"
`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.conf")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadFromFile(configPath)
	if err != nil {
		t.Fatalf("loadFromFile failed: %v", err)
	}

	if cfg.APIToken != "quoted_token" {
		t.Errorf("APIToken = %q, quotes should be stripped", cfg.APIToken)
	}
	if cfg.ZoneID != "quoted_zone" {
		t.Errorf("ZoneID = %q, quotes should be stripped", cfg.ZoneID)
	}
}

func TestApplyDefaults(t *testing.T) {
	cfg := Config{}
	applyDefaults(&cfg)

	if cfg.IPServiceURL != DefaultIPService {
		t.Errorf("IPServiceURL = %q, want %q", cfg.IPServiceURL, DefaultIPService)
	}
	if cfg.Interval != DefaultInterval {
		t.Errorf("Interval = %d, want %d", cfg.Interval, DefaultInterval)
	}
	if cfg.MaxRetries != DefaultMaxRetries {
		t.Errorf("MaxRetries = %d, want %d", cfg.MaxRetries, DefaultMaxRetries)
	}
	if cfg.IPFileName != DefaultIPFileName {
		t.Errorf("IPFileName = %q, want %q", cfg.IPFileName, DefaultIPFileName)
	}
	if cfg.LogFileName != DefaultLogFileName {
		t.Errorf("LogFileName = %q, want %q", cfg.LogFileName, DefaultLogFileName)
	}
}

func TestApplyEnvOverrides(t *testing.T) {
	os.Setenv("CF_API_TOKEN", "env_token")
	os.Setenv("CF_ZONE_ID", "env_zone")
	os.Setenv("CF_INTERVAL", "99")
	defer os.Unsetenv("CF_API_TOKEN")
	defer os.Unsetenv("CF_ZONE_ID")
	defer os.Unsetenv("CF_INTERVAL")

	cfg := Config{}
	applyEnvOverrides(&cfg)

	if cfg.APIToken != "env_token" {
		t.Errorf("APIToken = %q, want %q", cfg.APIToken, "env_token")
	}
	if cfg.ZoneID != "env_zone" {
		t.Errorf("ZoneID = %q, want %q", cfg.ZoneID, "env_zone")
	}
	if cfg.Interval != 99 {
		t.Errorf("Interval = %d, want %d", cfg.Interval, 99)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name:    "valid config",
			cfg:     Config{APIToken: "token", ZoneID: "zone", Records: []DNSRecord{{ID: "id", Name: "a.com"}}},
			wantErr: false,
		},
		{
			name:    "missing APIToken",
			cfg:     Config{ZoneID: "zone", Records: []DNSRecord{{ID: "id", Name: "a.com"}}},
			wantErr: true,
		},
		{
			name:    "missing ZoneID",
			cfg:     Config{APIToken: "token", Records: []DNSRecord{{ID: "id", Name: "a.com"}}},
			wantErr: true,
		},
		{
			name:    "no records",
			cfg:     Config{APIToken: "token", ZoneID: "zone"},
			wantErr: true,
		},
		{
			name:    "record missing ID",
			cfg:     Config{APIToken: "token", ZoneID: "zone", Records: []DNSRecord{{Name: "a.com"}}},
			wantErr: true,
		},
		{
			name:    "record missing Name",
			cfg:     Config{APIToken: "token", ZoneID: "zone", Records: []DNSRecord{{ID: "id"}}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMaskToken(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"1234567890123456", "12345678...3456"},
		{"short", "short"},
		{"123456789012", "1234...9012"},
		{"1234567890123", "12345678...0123"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := MaskToken(tt.input)
			if got != tt.want {
				t.Errorf("MaskToken(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
