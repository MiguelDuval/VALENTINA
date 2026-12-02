package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/scrypster/huginn/internal/valentina/domain"
	"github.com/scrypster/huginn/internal/valentina/sourceadapter"
)

const onboardingBody = `{"name":"Fixture feed","publisher":"Example publisher","source_type":"rss","retrieval_method":"rss","base_url":"https://example.com/feed.xml","terms_url":"https://example.com/terms","approval_status":"pending_review","rate_limits":{"minimum_interval_seconds":900,"max_parallel_requests":1,"daily_request_limit":4,"timeout_seconds":30,"max_response_bytes":16777216}}`

func TestSourceOnboardingFirstSearch(t *testing.T) {
	s := testServer(t)
	invoke := func(handler http.HandlerFunc, body, id string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		if id != "" {
			req.SetPathValue("id", id)
		}
		w := httptest.NewRecorder()
		handler(w, req)
		return w
	}
	w := invoke(s.handleCreateSource, onboardingBody, "")
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var src domain.Source
	if err := json.Unmarshal(w.Body.Bytes(), &src); err != nil {
		t.Fatal(err)
	}
	if src.SourceID == "" || src.ApprovalStatus != "pending_review" || sourceRunnable(&src) || src.TermsReviewedAt != nil {
		t.Fatal("registration must be pending")
	}
	if len(src.AllowedHosts) != 1 || src.AllowedHosts[0] != "example.com" || len(src.AllowedPathPrefixes) != 1 || src.AllowedPathPrefixes[0] != "/feed.xml" {
		t.Fatal("wrong derived scope")
	}
	runBody := `{"source_ids":["` + src.SourceID + `"]}`
	client := &fixtureFeedClient{body: syntheticRSS}
	adapter := sourceadapter.NewRSSAdapter("fixture", client, time.Second)
	s.fetchSource = func(ctx context.Context, item *domain.Source) (*sourceadapter.FetchResult, error) {
		return adapter.Fetch(ctx, item.SourceID, item.BaseURL)
	}
	if w = invoke(s.handleCreateResearchRun, runBody, ""); w.Code != 400 || client.calls != 0 {
		t.Fatal("unreviewed source was runnable")
	}
	if w = invoke(s.handleApproveSource, `{"approval_status":"approved","approval_reason":"test"}`, src.SourceID); w.Code != 400 {
		t.Fatal("missing review accepted")
	}
	stamp := time.Now().UTC().Format(time.RFC3339)
	approval := `{"approval_status":"approved","approval_reason":"Synthetic reviewed public feed","terms_reviewed_at":"` + stamp + `"}`
	if w = invoke(s.handleApproveSource, approval, src.SourceID); w.Code != 200 {
		t.Fatalf("approve: %d %s", w.Code, w.Body.String())
	}
	stored, err := s.store.GetSource(context.Background(), src.SourceID)
	if err != nil || !sourceRunnable(stored) {
		t.Fatalf("registered source not eligible: %v", err)
	}
	if w = invoke(s.handleTestSource, "", src.SourceID); w.Code != 200 || client.calls != 0 {
		t.Fatal("policy check made a fetch or failed")
	}
	if w = invoke(s.handleCreateResearchRun, runBody, ""); w.Code != 201 || client.calls != 1 {
		t.Fatalf("run: %d %s, calls %d", w.Code, w.Body.String(), client.calls)
	}
	var result struct{ Run domain.ResearchRun }
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Run.Status != "completed" || result.Run.CandidateCount != 1 {
		t.Fatalf("unexpected run: %+v %v", result, err)
	}
	ops, err := s.store.ListOpportunities(context.Background(), "", 10, 0)
	if err != nil || len(ops) != 1 || ops[0].Status != domain.OpportunityStatusCandidate || len(ops[0].SourceEvidenceIDs) != 1 {
		t.Fatalf("first candidate not persisted: %v", err)
	}
	if w = invoke(s.handlePauseSource, `{"approval_status":"paused","approval_reason":"operator pause"}`, src.SourceID); w.Code != 200 {
		t.Fatalf("pause: %s", w.Body.String())
	}
	stored, err = s.store.GetSource(context.Background(), src.SourceID)
	if err != nil || stored.TermsReviewedAt == nil || sourceRunnable(stored) {
		t.Fatal("pause must keep review date and block run")
	}
	if w = invoke(s.handleApproveSource, approval, src.SourceID); w.Code != 200 {
		t.Fatalf("resume: %s", w.Body.String())
	}
	if w = invoke(s.handleApproveSource, approval, src.SourceID); w.Code != 200 {
		t.Fatal("legacy approved profile cannot be reviewed again")
	}
}

func TestSourceOnboardingRejectsUnsafeInput(t *testing.T) {
	for _, tc := range []struct{ old, new string }{
		{"pending_review", "approved"},
		{"https://example.com/feed.xml", "http://example.com/feed.xml"},
		{"https://example.com/feed.xml", "https://127.0.0.1/feed.xml"},
		{"https://example.com/feed.xml", "https://user:pass@example.com/feed.xml"},
		{"https://example.com/feed.xml", "https://example.com/feed.xml?token=synthetic"},
		{"https://example.com/feed.xml", "https://example.com/"},
		{"https://example.com/feed.xml", "https://example.com/a/../feed.xml"},
		{"https://example.com/feed.xml", "https://example.com:8443/feed.xml"},
		{"https://example.com/terms", "javascript:alert(1)"},
		{"16777216", "16777217"},
		{"900", "0"},
	} {
		t.Run(tc.new, func(t *testing.T) {
			s := testServer(t)
			w := httptest.NewRecorder()
			s.handleCreateSource(w, httptest.NewRequest("POST", "/", strings.NewReader(strings.Replace(onboardingBody, tc.old, tc.new, 1))))
			if w.Code != 400 {
				t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
			}
			rows, err := s.store.ListSources(context.Background())
			if err != nil || len(rows) != 0 {
				t.Fatal("invalid source saved")
			}
		})
	}
}
