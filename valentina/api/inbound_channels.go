package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/scrypster/huginn/internal/secrets"
	"github.com/scrypster/huginn/internal/valentina/domain"
	"github.com/scrypster/huginn/internal/valentina/sourcepolicy"
)

func (s *Server) inboundChannelRoutes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /api/v1/valentina/inbound-channels":                  s.handleChannels,
		"POST /api/v1/valentina/inbound-channels":                 s.handleCreateChannel,
		"POST /api/v1/valentina/inbound-channels/{id}/settings":   s.handleChannelSettings,
		"POST /api/v1/valentina/inbound-channels/{id}/credential": s.handleChannelCredential,
		"POST /api/v1/valentina/inbound-channels/{id}/import":     s.handleChannelImport,
		"POST /api/v1/valentina/inbound-channels/{id}/poll":       s.handleChannelPoll,
	}
}

var channelKinds = map[string]bool{"website": true, "email": true, "facebook": true, "instagram": true, "whatsapp": true, "telegram": true, "other": true}
var channelIDRE = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func channelSlot(id string) string   { return "valentina-inbound-" + id }
func channelKeyRef(id string) string { return "keyring:huginn:" + channelSlot(id) }
func safeChannelText(v string, n int) bool {
	return utf8.RuneCountInString(v) <= n && !strings.ContainsRune(v, 0) && strings.IndexFunc(v, unicode.IsControl) < 0
}
func channelEndpoint(raw string) (*url.URL, error) {
	u, e := publicSourceURL(raw)
	if e != nil || u.RawQuery != "" || u.Path == "" || u.Path == "/" || strings.ContainsAny(u.Path, "\\%") || u.RawPath != "" || path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") {
		return nil, errors.New("exact HTTPS endpoint without query or credentials required")
	}
	return u, nil
}

type channelView struct {
	*domain.InboundChannel
	CredentialConfigured bool `json:"credential_configured"`
	PushConfigured       bool `json:"push_configured"`
}

func (s *Server) resolveChannelToken(id string) (string, error) {
	if !channelIDRE.MatchString(id) {
		return "", errors.New("invalid channel id")
	}
	if s.inboundCredential != nil {
		return s.inboundCredential(id)
	}
	return secrets.Resolve(channelKeyRef(id))
}
func (s *Server) viewChannel(c *domain.InboundChannel) channelView {
	// Only presence, never the secret or its reference, leaves the server.
	has := false
	if isPollMode(c.Mode) && channelIDRE.MatchString(c.ID) {
		v, e := s.resolveChannelToken(c.ID)
		has = e == nil && v != ""
	}
	return channelView{c, has, strings.TrimSpace(intakeSecret) != ""}
}
func (s *Server) handleChannels(w http.ResponseWriter, r *http.Request) {
	rows, e := s.store.ListInboundChannels(r.Context())
	if e != nil {
		writeError(w, 503, "inbound channel registry unavailable")
		return
	}
	out := make([]channelView, 0, len(rows))
	for _, c := range rows {
		out = append(out, s.viewChannel(c))
	}
	writeJSON(w, 200, map[string]any{"channels": out, "signed_intake_configured": strings.TrimSpace(intakeSecret) != ""})
}

type channelCreate struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Account  string `json:"account"`
	Mode     string `json:"mode"`
	Endpoint string `json:"endpoint,omitempty"`
	Confirm  bool   `json:"confirm"`
}

func (s *Server) handleCreateChannel(w http.ResponseWriter, r *http.Request) {
	var b channelCreate
	if withJSON(r, &b) != nil {
		writeError(w, 400, "invalid channel")
		return
	}
	b.Name = strings.TrimSpace(b.Name)
	b.Account = strings.TrimSpace(b.Account)
	b.Endpoint = strings.TrimSpace(b.Endpoint)
	if !b.Confirm || !channelKinds[b.Kind] || b.Name == "" || b.Account == "" || !safeChannelText(b.Name, 100) || !safeChannelText(b.Account, 240) || (b.Mode != "manual_import" && b.Mode != "signed_push" && !isPollMode(b.Mode)) {
		writeError(w, 400, "channel configuration and ownership confirmation required")
		return
	}
	switch b.Mode {
	case "json_poll":
		if _, e := channelEndpoint(b.Endpoint); e != nil {
			writeError(w, 400, "invalid poll endpoint")
			return
		}
	case "imap_poll":
		b.Endpoint = strings.ToLower(b.Endpoint)
		if b.Kind != "email" || !validIMAPHost(b.Endpoint) || !validMailboxAccount(b.Account) {
			writeError(w, 400, "valid IMAP hostname and mailbox required")
			return
		}
	case "telegram_bot":
		account := strings.TrimPrefix(b.Account, "@")
		if b.Kind != "telegram" || b.Endpoint != "" || !botAccountRE.MatchString(account) {
			writeError(w, 400, "valid Telegram bot username required")
			return
		}
		b.Account = "@" + strings.ToLower(account)
	default:
		if b.Endpoint != "" {
			writeError(w, 400, "endpoint only allowed for polling")
			return
		}
	}
	c := &domain.InboundChannel{Name: b.Name, Kind: b.Kind, Account: b.Account, Mode: b.Mode, Endpoint: b.Endpoint, Enabled: false}
	if e := s.store.CreateInboundChannel(r.Context(), c); e != nil {
		if errors.Is(e, domain.ErrChannelDuplicate) {
			writeError(w, 409, "inbound channel already exists")
		} else {
			writeError(w, 503, "channel could not be saved")
		}
		return
	}
	writeJSON(w, 201, s.viewChannel(c))
}
func (s *Server) handleChannelSettings(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var b struct {
		Name    string `json:"name,omitempty"`
		Enabled bool   `json:"enabled"`
		Confirm bool   `json:"confirm"`
	}
	if !channelIDRE.MatchString(id) || withJSON(r, &b) != nil || !safeChannelText(b.Name, 100) || (b.Enabled && !b.Confirm) {
		writeError(w, 400, "invalid channel settings")
		return
	}
	c, e := s.store.GetInboundChannel(r.Context(), id)
	if e != nil {
		writeError(w, 404, "inbound channel unavailable")
		return
	}
	if b.Enabled && isPollMode(c.Mode) && !s.viewChannel(c).CredentialConfigured {
		writeError(w, 409, "poll credential required")
		return
	}
	if b.Enabled && c.Mode == "signed_push" && strings.TrimSpace(intakeSecret) == "" {
		writeError(w, 409, "signed intake is not configured")
		return
	}
	if e = s.store.SetInboundChannel(r.Context(), id, strings.TrimSpace(b.Name), b.Enabled); e != nil {
		writeError(w, 503, "channel settings unavailable")
		return
	}
	c, e = s.store.GetInboundChannel(r.Context(), id)
	if e != nil {
		writeError(w, 503, "channel settings unavailable")
		return
	}
	writeJSON(w, 200, s.viewChannel(c))
}
func (s *Server) handleChannelCredential(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var b struct {
		Token string `json:"token"`
	}
	if !channelIDRE.MatchString(id) || withJSON(r, &b) != nil {
		writeError(w, 400, "invalid channel credential")
		return
	}
	if !s.inboundPollMu.TryLock() {
		writeError(w, 409, "another channel poll is active")
		return
	}
	defer s.inboundPollMu.Unlock()
	c, e := s.store.GetInboundChannel(r.Context(), id)
	if e != nil || !isPollMode(c.Mode) || c.Enabled {
		writeError(w, 409, "pause the polling channel before changing its credential")
		return
	}
	if !validNativeCredential(c.Mode, b.Token) {
		writeError(w, 400, "invalid channel credential")
		return
	}
	if _, e = secrets.Store(channelSlot(id), b.Token); e != nil {
		writeError(w, 503, "credential storage unavailable")
		return
	}
	writeJSON(w, 200, map[string]bool{"credential_configured": true})
}

// Explicit normalized envelope for authorized adapters. No arbitrary agent
// commands, provider payloads, attachments, or inferred consent.
type normalizedLeadEvent struct {
	ExternalID      string     `json:"external_id"`
	RequestSummary  string     `json:"request_summary"`
	OriginalContent string     `json:"original_content,omitempty"`
	ContactName     string     `json:"contact_name,omitempty"`
	ContactEmail    string     `json:"contact_email,omitempty"`
	ContactPhone    string     `json:"contact_phone,omitempty"`
	Location        string     `json:"location,omitempty"`
	PrivacyNotice   *bool      `json:"privacy_notice,omitempty"`
	ConsentAt       *time.Time `json:"consent_at,omitempty"`
	ReceivedAt      *time.Time `json:"received_at,omitempty"`
}
type normalizedLeadBatch struct {
	Events []normalizedLeadEvent `json:"events"`
}

func eventPointer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
func normalizeChannelEvents(events []normalizedLeadEvent) ([]domain.ChannelLeadEvent, error) {
	if events == nil || len(events) > 100 {
		return nil, errors.New("invalid event batch")
	}
	out := make([]domain.ChannelLeadEvent, 0, len(events))
	now := time.Now().UTC()
	for _, e := range events {
		e.ExternalID = strings.TrimSpace(e.ExternalID)
		e.RequestSummary = strings.TrimSpace(e.RequestSummary)
		if e.ExternalID == "" || !safeChannelText(e.ExternalID, 200) || e.RequestSummary == "" || utf8.RuneCountInString(e.RequestSummary) > 2000 || utf8.RuneCountInString(e.OriginalContent) > 8000 || strings.ContainsRune(e.RequestSummary, 0) || strings.ContainsRune(e.OriginalContent, 0) || !safeChannelText(e.ContactName, 200) || !safeChannelText(e.ContactEmail, 320) || !safeChannelText(e.ContactPhone, 80) || !safeChannelText(e.Location, 300) {
			return nil, errors.New("invalid event")
		}
		if e.ReceivedAt != nil && (e.ReceivedAt.IsZero() || e.ReceivedAt.After(now.Add(5*time.Minute))) {
			return nil, errors.New("invalid receipt time")
		}
		if e.ConsentAt != nil && (e.ConsentAt.IsZero() || e.ConsentAt.After(now.Add(5*time.Minute))) {
			return nil, errors.New("invalid consent time")
		}
		raw, err := json.Marshal(e)
		if err != nil {
			return nil, err
		}
		digest := sha256.Sum256(raw)
		lead := &domain.InboundLead{RequestSummary: e.RequestSummary, OriginalContent: eventPointer(e.OriginalContent), PrivacyNotice: e.PrivacyNotice, ConsentAt: e.ConsentAt}
		if e.ReceivedAt != nil {
			lead.ReceivedAt = e.ReceivedAt.UTC()
		}
		if e.Location != "" {
			lead.ProjectLocation = &domain.Location{LocationText: eventPointer(e.Location)}
		}
		if e.ContactName != "" || e.ContactEmail != "" || e.ContactPhone != "" {
			lead.ContactInfo = &domain.ContactInfo{Name: eventPointer(e.ContactName), Email: eventPointer(e.ContactEmail), Phone: eventPointer(e.ContactPhone)}
		}
		out = append(out, domain.ChannelLeadEvent{ExternalID: e.ExternalID, Digest: hex.EncodeToString(digest[:]), Lead: lead})
	}
	return out, nil
}
func respondChannelImport(w http.ResponseWriter, results []domain.ChannelLeadResult, e error) {
	respondChannelImportMetadata(w, results, e, 0, "")
}
func respondChannelImportMetadata(w http.ResponseWriter, results []domain.ChannelLeadResult, e error, skipped int, warning string) {
	if e != nil {
		switch {
		case errors.Is(e, domain.ErrIdempotencyConflict):
			writeError(w, 409, "event ID already used for different content")
		case errors.Is(e, domain.ErrChannelUnavailable):
			writeError(w, 409, "inbound channel unavailable")
		default:
			writeError(w, 503, "inbound events could not be saved")
		}
		return
	}
	n, d := 0, 0
	for _, r := range results {
		if r.Duplicate {
			d++
		} else {
			n++
		}
	}
	writeJSON(w, 200, map[string]any{"created": n, "duplicates": d, "results": results, "skipped": skipped, "warning": warning})
}
func (s *Server) handleChannelImport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var b struct {
		Events  []normalizedLeadEvent `json:"events"`
		Confirm bool                  `json:"confirm"`
	}
	if !channelIDRE.MatchString(id) || withJSON(r, &b) != nil || !b.Confirm {
		writeError(w, 400, "explicit import confirmation required")
		return
	}
	events, e := normalizeChannelEvents(b.Events)
	if e != nil || len(events) == 0 {
		writeError(w, 400, "invalid event batch")
		return
	}
	results, e := s.store.ImportChannelLeads(r.Context(), id, "manual_import", "", events)
	respondChannelImport(w, results, e)
}

// Authenticated, exact-destination normalized JSON GET. No redirects, no
// ambient proxy, no cookies, no arbitrary URLs or credential references.
func fetchChannelEvents(ctx context.Context, c *domain.InboundChannel, token string) ([]normalizedLeadEvent, error) {
	u, e := channelEndpoint(c.Endpoint)
	if e != nil || token == "" {
		return nil, errors.New("poll configuration invalid")
	}
	reviewed, e := time.Parse(time.RFC3339, c.ReviewedAt)
	if e != nil {
		return nil, e
	}
	daily := 48
	profile := &sourcepolicy.SourceProfile{SourceID: c.ID, Name: c.Name, Publisher: c.Account, BaseURL: c.Endpoint, SourceType: sourcepolicy.SourceTypeOfficialAPI, AllowedHosts: []string{u.Hostname()}, AllowedPathPrefixes: []string{u.Path}, AllowedSchemes: []string{"https"}, ApprovalStatus: sourcepolicy.ApprovalApproved, ApprovalReason: "operator-approved owned channel adapter", TermsReviewedAt: &reviewed, TimeoutSeconds: 30, MaxResponseBytes: 1 << 20, MinimumIntervalSeconds: 60, DailyRequestLimit: &daily, MaxParallelRequests: 1, ExactURL: true, RejectRedirects: true}
	registry := sourcepolicy.NewRegistry()
	if e = registry.Register(profile); e != nil {
		return nil, e
	}
	client, e := sourcepolicy.NewValidatedHTTPClient(sourcepolicy.NewPolicyGateway(registry), c.ID, profile)
	if e != nil {
		return nil, e
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, c.Endpoint, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	typ, _, e := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if e != nil || typ != "application/json" || resp.StatusCode != 200 {
		return nil, errors.New("adapter did not return JSON")
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if e != nil || len(raw) > 1<<20 {
		return nil, errors.New("adapter response too large")
	}
	var b normalizedLeadBatch
	if withJSONFromBytes(raw, &b) != nil || b.Events == nil {
		return nil, errors.New("invalid adapter response")
	}
	return b.Events, nil
}
func (s *Server) handleChannelPoll(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var b struct {
		Confirm bool `json:"confirm"`
	}
	if !channelIDRE.MatchString(id) || withJSON(r, &b) != nil || !b.Confirm {
		writeError(w, 400, "explicit poll confirmation required")
		return
	}
	if !s.inboundPollMu.TryLock() {
		writeError(w, 409, "another channel poll is active")
		return
	}
	defer s.inboundPollMu.Unlock()
	c, e := s.store.GetInboundChannel(r.Context(), id)
	if e != nil || !c.Enabled || !isPollMode(c.Mode) {
		writeError(w, 409, "inbound channel unavailable")
		return
	}
	token, e := s.resolveChannelToken(id)
	if e != nil || token == "" {
		writeError(w, 409, "poll credential required")
		return
	}
	if e = s.store.ReserveChannelPoll(r.Context(), id, time.Now()); e != nil {
		if errors.Is(e, domain.ErrChannelPollQuota) {
			writeError(w, 429, "inbound channel poll quota unavailable")
		} else {
			writeError(w, 409, "inbound channel unavailable")
		}
		return
	}
	status := "failed"
	defer func() {
		ctx, stop := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
		defer stop()
		_ = s.store.FinishChannelPoll(ctx, id, status)
	}()
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	var batch nativePollBatch
	switch c.Mode {
	case "json_poll":
		fetch := s.inboundFetcher
		if fetch == nil {
			fetch = fetchChannelEvents
		}
		batch.events, e = fetch(ctx, c, token)
	case "telegram_bot", "imap_poll":
		if s.nativeInboundFetcher != nil {
			batch, e = s.nativeInboundFetcher(ctx, c, token)
		} else if c.Mode == "telegram_bot" {
			batch, e = telegramBatch(ctx, telegramHTTPClient(), c, token)
		} else {
			batch, e = s.fetchIMAP(ctx, c, token)
		}
	}
	if e != nil {
		// Native provider error strings may contain credentials or server text.
		// Return only fixed, reviewed diagnostics.
		switch c.Mode {
		case "telegram_bot":
			writeError(w, 502, "Telegram poll failed; check bot token, username and exclusive Bot API access")
		case "imap_poll":
			writeError(w, 502, "IMAP poll failed; check mailbox, host, app password and IMAP access")
		default:
			writeError(w, 502, "channel adapter unavailable or invalid response")
		}
		return
	}
	events, e := normalizeChannelEvents(batch.events)
	if e != nil {
		writeError(w, 502, "invalid adapter event batch")
		return
	}
	results, e := s.store.ImportChannelLeadsWithCursor(ctx, id, c.Mode, "", events, batch.imapCursor)
	if e == nil {
		if batch.acknowledge != nil {
			if err := batch.acknowledge(ctx); err != nil {
				respondChannelImportMetadata(w, results, nil, batch.skipped, "telegram_ack_failed")
				return
			}
		}
		status = "completed"
	}
	respondChannelImportMetadata(w, results, e, batch.skipped, batch.warning)
}
