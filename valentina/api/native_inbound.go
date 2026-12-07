package api

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/scrypster/huginn/internal/valentina/domain"
	"github.com/scrypster/huginn/internal/valentina/sourcepolicy"
)

const telegramHost = "api.telegram.org"
const nativeBatchLimit = 30

var botAccountRE = regexp.MustCompile("^[A-Za-z0-9_]{5,32}$")
var botTokenRE = regexp.MustCompile("^[0-9]{5,20}:[A-Za-z0-9_-]{20,128}$")
var imapHostRE = regexp.MustCompile("^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$")

func isPollMode(mode string) bool {
	return mode == "json_poll" || mode == "telegram_bot" || mode == "imap_poll"
}
func validIMAPHost(host string) bool {
	if len(host) > 253 || !imapHostRE.MatchString(host) || net.ParseIP(host) != nil {
		return false
	}
	// Also reject local/reserved names under the existing source policy.
	_, err := publicSourceURL("https://" + host + "/inbox")
	return err == nil
}
func validMailboxAccount(account string) bool {
	a, err := mail.ParseAddress(account)
	return err == nil && a.Address == account && strings.IndexFunc(account, unicode.IsSpace) < 0
}
func validNativeCredential(mode, token string) bool {
	if len(token) < 8 || len(token) > 4096 || strings.IndexFunc(token, unicode.IsControl) >= 0 {
		return false
	}
	switch mode {
	case "telegram_bot":
		return botTokenRE.MatchString(token)
	case "imap_poll":
		return strings.TrimSpace(token) != ""
	default:
		return strings.IndexFunc(token, unicode.IsSpace) < 0
	}
}

type nativePollBatch struct {
	events     []normalizedLeadEvent
	skipped    int
	warning    string
	imapCursor *domain.IMAPCursor
	// Telegram confirms only after the local transaction has committed.
	acknowledge func(context.Context) error
}

func limitedText(s string, max int, multiline bool) string {
	s = strings.ToValidUTF8(s, "\uFFFD")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			if multiline && (r == '\n' || r == '\t') {
				return r
			}
			if r == '\r' {
				return -1
			}
			return ' '
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return strings.TrimSpace(s)
}

type telegramResponse struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
}
type telegramIdentity struct {
	IsBot    bool   `json:"is_bot"`
	Username string `json:"username"`
}
type telegramUpdate struct {
	ID      int64 `json:"update_id"`
	Message *struct {
		ID      int64  `json:"message_id"`
		Date    int64  `json:"date"`
		Text    string `json:"text"`
		Caption string `json:"caption"`
		Chat    struct {
			ID   int64  `json:"id"`
			Type string `json:"type"`
		} `json:"chat"`
		From *struct {
			IsBot     bool   `json:"is_bot"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Username  string `json:"username"`
		} `json:"from"`
	} `json:"message"`
}

func telegramHTTPClient() *http.Client {
	return &http.Client{Timeout: 12 * time.Second, Transport: &http.Transport{
		Proxy: nil, DisableKeepAlives: true, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr != telegramHost+":443" {
				return nil, errors.New("unapproved Telegram destination")
			}
			return sourcepolicy.DialApprovedPublicHost(ctx, telegramHost, "443")
		},
		ResponseHeaderTimeout: 10 * time.Second,
	}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func telegramCall(ctx context.Context, client *http.Client, token, method string, values url.Values, target any) error {
	if !botTokenRE.MatchString(token) || (method != "getMe" && method != "getUpdates") {
		return errors.New("invalid Telegram configuration")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+telegramHost+"/bot"+token+"/"+method, strings.NewReader(values.Encode()))
	if err != nil {
		return errors.New("Telegram request unavailable")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	// Never propagate an error containing the provider token in the URL.
	if err != nil {
		return errors.New("Telegram API unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("Telegram rejected the request")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 {
		return errors.New("invalid Telegram response")
	}
	var envelope telegramResponse
	if json.Unmarshal(raw, &envelope) != nil || !envelope.OK || json.Unmarshal(envelope.Result, target) != nil {
		return errors.New("invalid Telegram response")
	}
	return nil
}

func telegramBatch(ctx context.Context, client *http.Client, c *domain.InboundChannel, token string) (nativePollBatch, error) {
	var bot telegramIdentity
	if err := telegramCall(ctx, client, token, "getMe", nil, &bot); err != nil || !bot.IsBot || !strings.EqualFold(bot.Username, strings.TrimPrefix(c.Account, "@")) {
		return nativePollBatch{}, errors.New("Telegram bot identity does not match the channel")
	}
	var updates []telegramUpdate
	params := url.Values{"limit": {strconv.Itoa(nativeBatchLimit)}, "timeout": {"0"}, "allowed_updates": {"[\"message\"]"}}
	// No persisted offset is needed: the next call without an offset reads the
	// oldest unconfirmed updates. The acknowledgement call is made after commit.
	if err := telegramCall(ctx, client, token, "getUpdates", params, &updates); err != nil || updates == nil || len(updates) > nativeBatchLimit {
		return nativePollBatch{}, errors.New("Telegram polling unavailable")
	}
	batch := nativePollBatch{events: make([]normalizedLeadEvent, 0, len(updates))}
	var high int64
	for _, u := range updates {
		if u.ID <= 0 || u.ID >= 1<<62 || u.ID <= high {
			return nativePollBatch{}, errors.New("invalid Telegram update order")
		}
		high = u.ID
		m := u.Message
		if m == nil || m.ID <= 0 || m.Chat.ID <= 0 || m.Chat.Type != "private" || m.From == nil || m.From.IsBot {
			batch.skipped++
			continue
		}
		body := limitedText(m.Text, 8000, true)
		if body == "" {
			body = limitedText(m.Caption, 8000, true)
		}
		if body == "" || strings.HasPrefix(body, "/start") || strings.HasPrefix(body, "/help") {
			batch.skipped++
			continue
		}
		received := time.Unix(m.Date, 0).UTC()
		if m.Date <= 0 || received.After(time.Now().Add(5*time.Minute)) {
			return nativePollBatch{}, errors.New("invalid Telegram receipt time")
		}
		name := limitedText(strings.TrimSpace(m.From.FirstName+" "+m.From.LastName), 200, false)
		if name == "" && m.From.Username != "" {
			name = limitedText("@"+m.From.Username, 200, false)
		}
		batch.events = append(batch.events, normalizedLeadEvent{
			ExternalID:     fmt.Sprintf("tg:%d:%d", m.Chat.ID, m.ID),
			RequestSummary: limitedText(body, 2000, true), OriginalContent: body, ContactName: name, ReceivedAt: &received,
		})
	}
	if high > 0 {
		batch.acknowledge = func(ctx context.Context) error {
			// A higher offset acknowledges only the updates already imported (or
			// explicitly skipped). Any fresh updates returned here remain unconfirmed.
			var next []telegramUpdate
			return telegramCall(ctx, client, token, "getUpdates", url.Values{"offset": {strconv.FormatInt(high+1, 10)}, "limit": {"1"}, "timeout": {"0"}, "allowed_updates": {"[\"message\"]"}}, &next)
		}
	}
	return batch, nil
}
