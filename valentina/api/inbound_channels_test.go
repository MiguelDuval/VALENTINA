package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/scrypster/huginn/internal/valentina/domain"
)

func channelPost(t *testing.T, h http.HandlerFunc, id string, b any) *httptest.ResponseRecorder {
	t.Helper()
	raw, e := json.Marshal(b)
	if e != nil {
		t.Fatal(e)
	}
	r := httptest.NewRequest("POST", "/", strings.NewReader(string(raw)))
	r.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h(w, r)
	return w
}
func fixtureChannel(t *testing.T, s *Server, kind, account, mode, endpoint string) *domain.InboundChannel {
	t.Helper()
	w := businessPost(t, s.handleCreateChannel, channelCreate{Name: "Synthetic channel " + account, Kind: kind, Account: account, Mode: mode, Endpoint: endpoint, Confirm: true})
	if w.Code != 201 {
		t.Fatalf("create channel %d %s", w.Code, w.Body.String())
	}
	var c domain.InboundChannel
	if e := json.Unmarshal(w.Body.Bytes(), &c); e != nil {
		t.Fatal(e)
	}
	if c.ID == "" || c.Enabled {
		t.Fatal("channel not saved paused")
	}
	return &c
}
func enableChannel(t *testing.T, s *Server, c *domain.InboundChannel) {
	t.Helper()
	w := channelPost(t, s.handleChannelSettings, c.ID, map[string]any{"enabled": true, "confirm": true})
	if w.Code != 200 {
		t.Fatalf("enable channel %d %s", w.Code, w.Body.String())
	}
}
func TestInboundChannelAtomicImportAndAttribution(t *testing.T) {
	s := testServer(t)
	defer s.store.Close()
	c := fixtureChannel(t, s, "instagram", "fixture-page", "manual_import", "")
	other := fixtureChannel(t, s, "instagram", "fixture-page-2", "manual_import", "")
	event := normalizedLeadEvent{ExternalID: "msg-001", RequestSummary: "Synthetic repair request", ContactEmail: "synthetic@example.test"}
	importBatch := func(id string, events ...normalizedLeadEvent) *httptest.ResponseRecorder {
		return channelPost(t, s.handleChannelImport, id, map[string]any{"events": events, "confirm": true})
	}
	if w := importBatch(c.ID, event); w.Code != 409 {
		t.Fatal("paused channel accepted import", w.Code)
	}
	enableChannel(t, s, c)
	enableChannel(t, s, other)
	if w := importBatch(c.ID, event); w.Code != 200 || !strings.Contains(w.Body.String(), `"created":1`) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := importBatch(c.ID, event); w.Code != 200 || !strings.Contains(w.Body.String(), `"duplicates":1`) {
		t.Fatal("idempotency failed", w.Code, w.Body.String())
	}
	changed := event
	changed.RequestSummary = "Different"
	if w := importBatch(c.ID, normalizedLeadEvent{ExternalID: "msg-002", RequestSummary: "Other event"}, changed); w.Code != 409 {
		t.Fatal("conflicting batch accepted", w.Code)
	}
	if w := importBatch(other.ID, event); w.Code != 200 || !strings.Contains(w.Body.String(), `"created":1`) {
		t.Fatal("cross-channel event id collided", w.Code)
	}
	leads, e := s.store.ListInboundLeads(context.Background(), "new", 100, 0, c.ID)
	if e != nil || len(leads) != 1 || leads[0].ConsentAt != nil || leads[0].PrivacyNotice != nil || leads[0].ChannelMessageRef == nil || !strings.HasPrefix(*leads[0].ChannelMessageRef, c.ID+":") {
		t.Fatal("attribution, atomicity or consent semantics failed", e)
	}
	count, e := s.store.GetInboundChannel(context.Background(), c.ID)
	if e != nil || count.ReceivedCount != 1 || count.LastReceivedAt == "" {
		t.Fatal("channel counts failed", e)
	}
	w := businessPost(t, s.handleCreateChannel, channelCreate{Name: "Duplicate", Kind: c.Kind, Account: c.Account, Mode: "manual_import", Confirm: true})
	if w.Code != 409 {
		t.Fatal("duplicate account allowed", w.Code)
	}
	w = channelPost(t, s.handleChannelSettings, c.ID, map[string]any{"enabled": false})
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = importBatch(c.ID, event); w.Code != 409 {
		t.Fatal("paused replay accepted")
	}
	if w = channelPost(t, s.handleChannelImport, other.ID, map[string]any{"events": []normalizedLeadEvent{event}, "confirm": false}); w.Code != 400 {
		t.Fatal("confirmation not enforced")
	}
}
func TestRegisteredSignedIntakeAndPause(t *testing.T) {
	const secret = "synthetic-intake-only-not-production-0123456789"
	if e := WithIntakeSecret(secret); e != nil {
		t.Fatal(e)
	}
	defer WithIntakeSecret("")
	s := testServer(t)
	defer s.store.Close()
	c := fixtureChannel(t, s, "website", "example.test", "signed_push", "")
	enableChannel(t, s, c)
	send := func(kind, channel string) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"request_summary":"Synthetic inquiry","inbound_channel":%q,"channel_id":%q,"consent":true,"privacy_notice":true,"idempotency_key":"synthetic-key-001"}`, kind, channel)
		r := httptest.NewRequest("POST", "/api/v1/valentina/intake", strings.NewReader(body))
		r.RemoteAddr = "198.51.100.95:1234"
		signV2(r, body, secret, fmt.Sprint(time.Now().Unix()))
		w := httptest.NewRecorder()
		s.handleIntakeLead(w, r)
		return w
	}
	if w := send("email", c.ID); w.Code != 409 {
		t.Fatal("wrong kind accepted", w.Code)
	}
	if w := send("website", c.ID); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := send("website", c.ID); w.Code != 200 {
		t.Fatal("signed replay failed", w.Code)
	}
	if e := s.store.SetInboundChannel(context.Background(), c.ID, "", false); e != nil {
		t.Fatal(e)
	}
	if w := send("website", c.ID); w.Code != 409 {
		t.Fatal("paused signed channel accepted", w.Code)
	}
	leads, e := s.store.ListInboundLeads(context.Background(), "", 10, 0, c.ID)
	if e != nil || len(leads) != 1 || leads[0].ConsentAt == nil {
		t.Fatal("signed attribution failed", e)
	}
}
func TestChannelPollingReservesQuotaAndRejectsUnsafeEndpoint(t *testing.T) {
	s := testServer(t)
	defer s.store.Close()
	for _, url := range []string{"http://example.test/a", "https://127.0.0.1/a", "https://example.test/a?token=x", "https://example.test/a/../b", "https://u:p@example.test/a"} {
		w := businessPost(t, s.handleCreateChannel, channelCreate{Name: "Synthetic", Kind: "email", Account: "fixture", Mode: "json_poll", Endpoint: url, Confirm: true})
		if w.Code != 400 {
			t.Fatal("unsafe endpoint accepted", url, w.Code)
		}
	}
	c := fixtureChannel(t, s, "email", "fixture-mailbox", "json_poll", "https://example.test/api/events")
	if w := channelPost(t, s.handleChannelSettings, c.ID, map[string]any{"enabled": true, "confirm": true}); w.Code != 409 {
		t.Fatal("missing credential enabled")
	}
	s.inboundCredential = func(id string) (string, error) {
		if id != c.ID {
			t.Fatal("wrong credential slot")
		}
		return "fixture-adapter-token", nil
	}
	enableChannel(t, s, c)
	calls := 0
	s.inboundFetcher = func(ctx context.Context, got *domain.InboundChannel, token string) ([]normalizedLeadEvent, error) {
		calls++
		if got.ID != c.ID || token != "fixture-adapter-token" {
			t.Fatal("wrong scoped adapter")
		}
		return []normalizedLeadEvent{{ExternalID: "fixture-1", RequestSummary: "Synthetic message"}}, nil
	}
	w := channelPost(t, s.handleChannelPoll, c.ID, map[string]any{"confirm": true})
	if w.Code != 200 || calls != 1 || strings.Contains(w.Body.String(), "fixture-adapter-token") {
		t.Fatal(w.Code, calls)
	}
	got, e := s.store.GetInboundChannel(context.Background(), c.ID)
	if e != nil || got.LastPollStatus != "completed" || got.ReceivedCount != 1 {
		t.Fatal("poll result not persisted", e)
	}
	if w = channelPost(t, s.handleChannelPoll, c.ID, map[string]any{"confirm": true}); w.Code != 429 || calls != 1 {
		t.Fatal("durable poll quota not enforced", w.Code)
	}
	w = httptest.NewRecorder()
	s.handleChannels(w, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(w.Body.String(), "fixture-adapter-token") || strings.Contains(w.Body.String(), "keyring:") {
		t.Fatal("credential leaked")
	}
}
