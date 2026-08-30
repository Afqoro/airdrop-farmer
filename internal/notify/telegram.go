package notify

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Telegram mengirim pesan via Bot API. Kalau Token/ChatID kosong,
// Send jadi no-op senyap (mode print-only) — praktis untuk testing.
type Telegram struct {
	Token  string
	ChatID string
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

func (t *Telegram) Send(text string) error {
	if t.Token == "" || t.ChatID == "" {
		return nil // belum dikonfigurasi → print-only
	}
	api := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.Token)
	form := url.Values{
		"chat_id": {t.ChatID},
		"text":    {text},
	}
	resp, err := httpClient.PostForm(api, form)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var out struct {
		Ok          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return fmt.Errorf("decode respons: %w", err)
	}
	if !out.Ok {
		return fmt.Errorf("telegram menolak: %s", strings.TrimSpace(out.Description))
	}
	return nil
}
