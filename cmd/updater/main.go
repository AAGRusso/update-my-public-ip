package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"update-my-public-ip/internal/cloudflare"
	"update-my-public-ip/internal/config"
	"update-my-public-ip/internal/network"
	"update-my-public-ip/internal/notify"
)

const AppVersion = "2.0"

func main() {
	daemon := flag.Bool("d", false, "Run in daemon mode (loop every Interval minutes)")
	showInfo := flag.Bool("info", false, "Show current configuration")
	configPath := flag.String("c", "", "Path to config file")
	flag.Parse()

	if *showInfo {
		runInfo(*configPath)
		return
	}

	cfg := loadConfig(*configPath)
	logFilePath := filepath.Join(getBaseDir(), cfg.LogFileName)

	if *daemon {
		runDaemon(cfg, logFilePath)
	} else {
		runOnce(cfg, logFilePath)
	}
}

func loadConfig(configPath string) config.Config {
	var cfg config.Config
	var err error

	if configPath != "" {
		cfg, err = config.LoadFrom(configPath)
	} else {
		cfg, err = config.Load()
	}

	if err != nil {
		log.Fatalf("Error cargando config: %v", err)
	}
	return cfg
}

func getBaseDir() string {
	exePath, _ := os.Executable()
	return filepath.Dir(exePath)
}

func runOnce(cfg config.Config, logFilePath string) {
	ipFile := filepath.Join(getBaseDir(), cfg.IPFileName)
	notifiers := notify.BuildNotifiers(cfg)

	doUpdate(cfg, ipFile, logFilePath, notifiers)
}

func runDaemon(cfg config.Config, logFilePath string) {
	logToFile(logFilePath, fmt.Sprintf("Modo daemon iniciado, intervalo: %d min", cfg.Interval))

	ticker := time.NewTicker(time.Duration(cfg.Interval) * time.Minute)
	defer ticker.Stop()

	ipFile := filepath.Join(getBaseDir(), cfg.IPFileName)
	notifiers := notify.BuildNotifiers(cfg)

	for range ticker.C {
		doUpdate(cfg, ipFile, logFilePath, notifiers)
	}
}

func doUpdate(cfg config.Config, ipFile, logFilePath string, notifiers []notify.Notifier) {
	currentIP, err := network.GetPublicIP(cfg.IPServiceURL, cfg.MaxRetries)
	if err != nil {
		msg := "ERROR obteniendo IP: " + err.Error()
		logToFile(logFilePath, msg)
		notify.NotifyAll(notifiers, notify.FormatErrorMessage("*global*", err.Error()))
		return
	}

	lastIP, _ := os.ReadFile(ipFile)
	lastIPStr := strings.TrimSpace(string(lastIP))

	if currentIP == lastIPStr {
		return
	}

	for _, rec := range cfg.Records {
		err := cloudflare.UpdateDNSRecord(cfg, rec, currentIP)
		if err != nil {
			msg := fmt.Sprintf("ERROR API [%s]: %s", rec.Name, err.Error())
			logToFile(logFilePath, msg)
			notify.NotifyAll(notifiers, notify.FormatErrorMessage(rec.Name, err.Error()))
			continue
		}

		msg := fmt.Sprintf("EXITO [%s]: %s -> %s", rec.Name, lastIPStr, currentIP)
		logToFile(logFilePath, msg)
		notify.NotifyAll(notifiers, notify.FormatSuccessMessage(rec.Name, lastIPStr, currentIP))
	}

	if err := os.WriteFile(ipFile, []byte(currentIP), 0644); err != nil {
		logToFile(logFilePath, "WARNING: no se pudo guardar IP: "+err.Error())
	}
}

func runInfo(configPath string) {
	cfg := loadConfig(configPath)

	tokenMasked := config.MaskToken(cfg.APIToken)
	ipFile := cfg.IPFileName

	fmt.Printf("--- update-my-public-ip v%s - Config Info ---\n", AppVersion)
	fmt.Printf("Config search:   %s, /etc/%s\n", config.ConfigFileName, config.ConfigFileName)
	fmt.Printf("Zone ID:         %s\n", cfg.ZoneID)
	fmt.Printf("API Token:       %s\n", tokenMasked)
	fmt.Printf("IP Service:      %s\n", cfg.IPServiceURL)
	fmt.Printf("Interval:        %d min\n", cfg.Interval)
	fmt.Printf("Max Retries:     %d\n", cfg.MaxRetries)
	fmt.Printf("Last IP file:    %s\n", ipFile)
	fmt.Printf("Log file:        %s\n", cfg.LogFileName)
	fmt.Printf("DNS Records:     %d\n", len(cfg.Records))

	for i, rec := range cfg.Records {
		proxied := "false"
		if rec.Proxied {
			proxied = "true"
		}
		fmt.Printf("  Record%d:       %s (%s) proxied=%s\n", i+1, rec.Name, rec.ID, proxied)
	}

	fmt.Printf("Telegram:        %v\n", cfg.NotifyTelegram)
	fmt.Printf("Webhook:         %v\n", cfg.NotifyWebhook)

	ipFilePath := filepath.Join(getBaseDir(), ipFile)
	lastIP, err := os.ReadFile(ipFilePath)
	if err == nil {
		fmt.Printf("Last known IP:   %s\n", strings.TrimSpace(string(lastIP)))
	} else {
		fmt.Printf("Last known IP:   (no disponible)\n")
	}

	currentIP, err := network.GetPublicIP(cfg.IPServiceURL, 1)
	if err == nil {
		fmt.Printf("Current IP:      %s\n", currentIP)
	} else {
		fmt.Printf("Current IP:      (error: %v)\n", err)
	}
}

func logToFile(path, message string) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Error abriendo log: %v", err)
		return
	}
	defer f.Close()

	entry := fmt.Sprintf("[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), message)
	f.WriteString(entry)
}
