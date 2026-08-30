package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type DNSRecord struct {
	ID      string
	Name    string
	Proxied bool
}

func DebugLog(debug bool, format string, a ...interface{}) {
	if !debug {
		return
	}
	msg := fmt.Sprintf(format, a...)
	fmt.Printf("[DEBUG] %s\n", msg)
}

type Config struct {
	Debug        bool
	APIToken     string
	ZoneID       string
	IPServiceURL string
	Interval     int
	MaxRetries   int
	IPFileName   string
	LogFileName  string
	Records      []DNSRecord
	// Notifications
	NotifyTelegram   bool
	TelegramBotToken string
	TelegramChatID   string
	NotifyWebhook    bool
	WebhookURL       string
}

const (
	DefaultIPFileName  = "ip_lastip.txt"
	DefaultLogFileName = "ip_updates.log"
	DefaultIPService   = "https://api.ipify.org"
	DefaultInterval    = 5
	DefaultMaxRetries  = 3
	ConfigFileName     = "update-my-public-ip.conf"
)

func Load() (Config, error) {
	exePath, _ := os.Executable()
	baseDir := filepath.Dir(exePath)

	// Search order: 1. alongside executable, 2. /etc/
	paths := []string{
		filepath.Join(baseDir, ConfigFileName),
		filepath.Join("/etc", ConfigFileName),
	}

	var configPath string
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			configPath = p
			break
		}
	}

	if configPath == "" {
		return Config{}, fmt.Errorf("config file not found in: %s", strings.Join(paths, ", "))
	}

	cfg, err := loadFromFile(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("error loading config from %s: %w", configPath, err)
	}

	applyDefaults(&cfg)
	applyEnvOverrides(&cfg)

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func LoadFrom(path string) (Config, error) {
	cfg, err := loadFromFile(path)
	if err != nil {
		return Config{}, err
	}

	applyDefaults(&cfg)
	applyEnvOverrides(&cfg)

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func loadFromFile(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	cfg := Config{}
	recordsMap := make(map[int]*DNSRecord)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, "=") || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		// Remove inline comments (only if preceded by space to avoid stripping URLs)
		if idx := strings.Index(val, " //"); idx >= 0 {
			val = strings.TrimSpace(val[:idx])
		} else if strings.HasPrefix(val, "//") {
			val = ""
		}
		// Remove quotes
		val = strings.Trim(val, "\"")

		switch key {
		case "Debug":
			cfg.Debug = val == "true"
		case "APIToken":
			cfg.APIToken = val
		case "ZoneID":
			cfg.ZoneID = val
		case "IPServiceURL":
			cfg.IPServiceURL = val
		case "Interval":
			cfg.Interval, _ = strconv.Atoi(val)
		case "MaxRetries":
			cfg.MaxRetries, _ = strconv.Atoi(val)
		case "IPFileName":
			cfg.IPFileName = val
		case "LogFileName":
			cfg.LogFileName = val
		case "NotifyTelegram":
			cfg.NotifyTelegram = val == "true"
		case "TelegramBotToken":
			cfg.TelegramBotToken = val
		case "TelegramChatID":
			cfg.TelegramChatID = val
		case "NotifyWebhook":
			cfg.NotifyWebhook = val == "true"
		case "WebhookURL":
			cfg.WebhookURL = val
		default:
			// Parse RecordN_ID, RecordN_Name, RecordN_Proxied
			if strings.HasPrefix(key, "Record") && strings.HasSuffix(key, "_ID") {
				num := strings.TrimSuffix(strings.TrimPrefix(key, "Record"), "_ID")
				idx, err := strconv.Atoi(num)
				if err == nil {
					if recordsMap[idx] == nil {
						recordsMap[idx] = &DNSRecord{}
					}
					recordsMap[idx].ID = val
				}
			} else if strings.HasPrefix(key, "Record") && strings.HasSuffix(key, "_Name") {
				num := strings.TrimSuffix(strings.TrimPrefix(key, "Record"), "_Name")
				idx, err := strconv.Atoi(num)
				if err == nil {
					if recordsMap[idx] == nil {
						recordsMap[idx] = &DNSRecord{}
					}
					recordsMap[idx].Name = val
				}
			} else if strings.HasPrefix(key, "Record") && strings.HasSuffix(key, "_Proxied") {
				num := strings.TrimSuffix(strings.TrimPrefix(key, "Record"), "_Proxied")
				idx, err := strconv.Atoi(num)
				if err == nil {
					if recordsMap[idx] == nil {
						recordsMap[idx] = &DNSRecord{}
					}
					recordsMap[idx].Proxied = val == "true"
				}
			}
		}
	}

	// Convert map to sorted slice
	for i := 1; ; i++ {
		if rec, ok := recordsMap[i]; ok {
			cfg.Records = append(cfg.Records, *rec)
		} else {
			break
		}
	}

	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.IPServiceURL == "" {
		cfg.IPServiceURL = DefaultIPService
	}
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultInterval
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = DefaultMaxRetries
	}
	if cfg.IPFileName == "" {
		cfg.IPFileName = DefaultIPFileName
	}
	if cfg.LogFileName == "" {
		cfg.LogFileName = DefaultLogFileName
	}
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("CF_DEBUG"); v != "" {
		cfg.Debug = v == "true"
	}
	if v := os.Getenv("CF_API_TOKEN"); v != "" {
		cfg.APIToken = v
	}
	if v := os.Getenv("CF_ZONE_ID"); v != "" {
		cfg.ZoneID = v
	}
	if v := os.Getenv("CF_IP_SERVICE_URL"); v != "" {
		cfg.IPServiceURL = v
	}
	if v := os.Getenv("CF_INTERVAL"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Interval = n
		}
	}
	if v := os.Getenv("CF_MAX_RETRIES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MaxRetries = n
		}
	}
	if v := os.Getenv("CF_IP_FILE"); v != "" {
		cfg.IPFileName = v
	}
	if v := os.Getenv("CF_LOG_FILE"); v != "" {
		cfg.LogFileName = v
	}
	if v := os.Getenv("CF_NOTIFY_TELEGRAM"); v != "" {
		cfg.NotifyTelegram = v == "true"
	}
	if v := os.Getenv("CF_TELEGRAM_BOT_TOKEN"); v != "" {
		cfg.TelegramBotToken = v
	}
	if v := os.Getenv("CF_TELEGRAM_CHAT_ID"); v != "" {
		cfg.TelegramChatID = v
	}
	if v := os.Getenv("CF_NOTIFY_WEBHOOK"); v != "" {
		cfg.NotifyWebhook = v == "true"
	}
	if v := os.Getenv("CF_WEBHOOK_URL"); v != "" {
		cfg.WebhookURL = v
	}
}

func validate(cfg Config) error {
	if cfg.APIToken == "" {
		return fmt.Errorf("APIToken is required")
	}
	if cfg.ZoneID == "" {
		return fmt.Errorf("ZoneID is required")
	}
	if len(cfg.Records) == 0 {
		return fmt.Errorf("at least one DNS record is required (Record1_ID + Record1_Name)")
	}
	for i, rec := range cfg.Records {
		if rec.ID == "" || rec.Name == "" {
			return fmt.Errorf("record %d: ID and Name are required", i+1)
		}
	}
	return nil
}

func MaskToken(token string) string {
	if len(token) <= 12 {
		if len(token) > 8 {
			return token[:4] + "..." + token[len(token)-4:]
		}
		return token
	}
	return token[:8] + "..." + token[len(token)-4:]
}
