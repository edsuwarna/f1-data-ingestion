package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/edsuwarna/f1-data-ingestion/internal/db"
)

type Notifier struct {
	sqlite *db.SQLiteStore
	client *http.Client
}

func New(sqlite *db.SQLiteStore) *Notifier {
	return &Notifier{
		sqlite: sqlite,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (n *Notifier) Send(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("[NOTIFY] %s", msg)

	n.sendDiscord(msg)
	n.sendSlack(msg)
	n.sendTelegram(msg)
}

func (n *Notifier) sendDiscord(msg string) {
	webhook := n.sqlite.GetSetting("notify_discord_webhook")
	if webhook == "" {
		return
	}

	payload := map[string]interface{}{
		"content": msg,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", webhook, bytes.NewReader(body))
	if err != nil {
		log.Printf("[NOTIFY] Discord error: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		log.Printf("[NOTIFY] Discord send error: %v", err)
		return
	}
	resp.Body.Close()
}

func (n *Notifier) sendSlack(msg string) {
	webhook := n.sqlite.GetSetting("notify_slack_webhook")
	if webhook == "" {
		return
	}

	payload := map[string]interface{}{
		"text": msg,
	}
	body, _ := json.Marshal(payload)

	resp, err := n.client.Post(webhook, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("[NOTIFY] Slack error: %v", err)
		return
	}
	resp.Body.Close()
}

func (n *Notifier) sendTelegram(msg string) {
	token := n.sqlite.GetSetting("notify_telegram_token")
	chatID := n.sqlite.GetSetting("notify_telegram_chat_id")
	if token == "" || chatID == "" {
		return
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	payload := map[string]interface{}{
		"chat_id": chatID,
		"text":    msg,
	}
	body, _ := json.Marshal(payload)

	resp, err := n.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("[NOTIFY] Telegram error: %v", err)
		return
	}
	resp.Body.Close()
}

func (n *Notifier) TestDiscord() error {
	webhook := n.sqlite.GetSetting("notify_discord_webhook")
	if webhook == "" {
		return fmt.Errorf("Discord webhook not configured")
	}
	return n.testWebhook(webhook, "🔔 F1 Ingester — Discord test message")
}

func (n *Notifier) TestSlack() error {
	webhook := n.sqlite.GetSetting("notify_slack_webhook")
	if webhook == "" {
		return fmt.Errorf("Slack webhook not configured")
	}
	return n.testWebhook(webhook, "🔔 F1 Ingester — Slack test message")
}

func (n *Notifier) TestTelegram() error {
	token := n.sqlite.GetSetting("notify_telegram_token")
	chatID := n.sqlite.GetSetting("notify_telegram_chat_id")
	if token == "" || chatID == "" {
		return fmt.Errorf("Telegram not configured")
	}
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	payload := map[string]string{"chat_id": chatID, "text": "🔔 F1 Ingester — Telegram test message"}
	body, _ := json.Marshal(payload)
	resp, err := n.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func (n *Notifier) testWebhook(url, payload string) error {
	resp, err := n.client.Post(url, "application/json", bytes.NewReader([]byte(payload)))
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
