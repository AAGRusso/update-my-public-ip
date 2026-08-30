package notify

import (
	"log"
	"update-my-public-ip/internal/config"
)

type Notifier interface {
	Name() string
	Send(message string) error
}

func BuildNotifiers(cfg config.Config) []Notifier {
	var notifiers []Notifier

	if cfg.NotifyTelegram && cfg.TelegramBotToken != "" && cfg.TelegramChatID != "" {
		notifiers = append(notifiers, NewTelegram(cfg.TelegramBotToken, cfg.TelegramChatID))
	}

	if cfg.NotifyWebhook && cfg.WebhookURL != "" {
		notifiers = append(notifiers, NewWebhook(cfg.WebhookURL))
	}

	return notifiers
}

func NotifyAll(notifiers []Notifier, message string) {
	for _, n := range notifiers {
		if err := n.Send(message); err != nil {
			log.Printf("Error en notificación %s: %v", n.Name(), err)
		}
	}
}

func FormatSuccessMessage(recordName, oldIP, newIP string) string {
	return "✅ IP actualizada\n" +
		"Registro: " + recordName + "\n" +
		"Anterior: " + oldIP + "\n" +
		"Nueva:    " + newIP
}

func FormatErrorMessage(recordName, errMsg string) string {
	return "❌ Error actualizando DNS\n" +
		"Registro: " + recordName + "\n" +
		"Error:    " + errMsg
}
