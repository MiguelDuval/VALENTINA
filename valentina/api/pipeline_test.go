package api

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/scrypster/huginn/internal/agents"
	"github.com/scrypster/huginn/internal/backend"
	"github.com/scrypster/huginn/internal/valentina/domain"
)

func approvedPipelineIndex(t *testing.T, s *Server) *domain.Source {
	t.Helper()
	terms := "https://freeserp.ai/docs.php"
	daily := 4
	src := &domain.Source{Name: "Synthetic index", Publisher: "Synthetic provider", SourceType: "official_api", RetrievalMethod: "freeserp_search", BaseURL: freeSerpEndpoint, TermsURL: &terms, RateLimits: domain.SourceRateLimits{MinimumIntervalSeconds: 900, MaxParallelRequests: 1, DailyRequestLimit: &daily, TimeoutSeconds: 30, MaxResponseBytes: 8388608}}
	if e := prepareSourceRegistration(src); e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	reason := "Synthetic reviewed fixture"
	src.ApprovalStatus = "approved"
	src.ApprovalReason = &reason
	src.TermsReviewedAt = &now
	if e := s.store.CreateSource(context.Background(), src); e != nil {
		t.Fatal(e)
	}
	if !sourceRunnable(src) {
		t.Fatal(sourceRunReason(src))
	}
	return src
}
func decodePipeline(t *testing.T, raw []byte) *domain.BusinessPipelineRun {
	t.Helper()
	var b struct {
		Run *domain.BusinessPipelineRun `json:"run"`
	}
	if e := json.Unmarshal(raw, &b); e != nil || b.Run == nil {
		t.Fatal("pipeline decode", e)
	}
	return b.Run
}
func TestPipelineExactNewIDsBlockedThenApprovedOriginal(t *testing.T) {
	s := testServer(t)
	defer s.store.Close()
	fakeBusinessServices(s)
	scout := createBusinessFixture(t, s, "scout", "Search", "fixture-scout", "Tiling")
	audit := createBusinessFixture(t, s, "auditor", "Audit", "fixture-audit", "Facts")
	assess := createBusinessFixture(t, s, "assessor", "Fit", "fixture-fit", "Fit")
	index := approvedPipelineIndex(t, s)
	old := &domain.Opportunity{Title: "Older unrelated", Summary: "Synthetic old row", OpportunityType: "unverified_search_hit", Status: domain.OpportunityStatusCandidate, DemandEvidenceType: domain.DemandEvidenceUnknown, SourceEvidenceIDs: []string{"fixture-old-evidence"}}
	if e := s.store.CreateOpportunity(context.Background(), old); e != nil {
		t.Fatal(e)
	}
	s.searchSource = func(ctx context.Context, src *domain.Source, scope scoutScope) (scoutResult, error) {
		if scope.Agent == nil || scope.Agent.Def.Name != scout.Name || src.SourceID != index.SourceID {
			t.Fatal("wrong selected scout or index")
		}
		return scoutResult{Agent: scout.Name, Query: "fixture search", Model: scout.Model, Locator: freeSerpEndpoint, ObservedAt: time.Now().UTC(), Hits: []scoutHit{{Title: "Synthetic first", URL: "https://example.com/public/one", Summary: "Synthetic demand hint", Publisher: "Fixture publisher"}, {Title: "Synthetic second", URL: "https://example.com/public/two", Summary: "Synthetic demand hint", Publisher: "Fixture publisher"}}}, nil
	}
	auditCalls, assessCalls, fetchCalls := 0, 0, 0
	expectOriginal := false
	s.businessAgents.complete = func(ctx context.Context, d agents.AgentDef, m []backend.Message) (*backend.ChatResponse, error) {
		all := m[len(m)-1].Content
		if strings.Contains(all, "Older unrelated") {
			t.Fatal("old opportunity analyzed")
		}
		if expectOriginal && !strings.Contains(all, "Exact synthetic original excerpt") {
			t.Fatal("original not passed to model")
		}
		if !expectOriginal && !strings.Contains(all, "blocked") {
			t.Fatal("missing blocked original context")
		}
		if d.Name == audit.Name {
			auditCalls++
			return &backend.ChatResponse{Content: "Synthetic audit output"}, nil
		}
		if d.Name == assess.Name {
			assessCalls++
			if !strings.Contains(all, "Synthetic audit output") {
				t.Fatal("audit output not passed")
			}
			return &backend.ChatResponse{Content: "Synthetic fit output"}, nil
		}
		t.Fatal("wrong model role")
		return nil, nil
	}
	s.publisherFetcher = func(ctx context.Context, src *domain.Source) (string, string, error) {
		fetchCalls++
		if !expectOriginal || src.BaseURL != "https://example.com/public/one" {
			t.Fatal("unauthorized publisher fetched")
		}
		return "Exact synthetic original excerpt about repair.", strings.Repeat("a", 64), nil
	}
	w := businessPost(t, s.handleCreatePipeline, pipelineRequest{Scout: scout.Name, Auditor: audit.Name, Assessor: assess.Name, SourceIDs: []string{index.SourceID}, Limit: 1, Confirm: true})
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	run := decodePipeline(t, w.Body.Bytes())
	if run.Status != "partial" || run.DiscoveredCount != 2 || run.ResearchRunID == "" || len(run.Items) != 1 || run.Items[0].OriginalStatus != "blocked" || run.Items[0].AuditStatus != "completed" || run.Items[0].AssessmentStatus != "completed" || auditCalls != 1 || assessCalls != 1 || fetchCalls != 0 {
		t.Fatal("incorrect first chain", run)
	}
	id := run.Items[0].OpportunityID
	if id == old.OpportunityID || run.Items[0].OriginalURL != "https://example.com/public/one" {
		t.Fatal("wrong candidate selected")
	}
	terms := "https://example.com/terms"
	page := &domain.Source{Name: "Synthetic original", Publisher: "Fixture publisher", SourceType: "html", RetrievalMethod: "publisher_page", BaseURL: run.Items[0].OriginalURL, TermsURL: &terms}
	if e := prepareSourceRegistration(page); e != nil {
		t.Fatal(e)
	}
	if publisherRunnable(page) {
		t.Fatal("pending page runnable")
	}
	now := time.Now().UTC()
	reason := "Synthetic exact scope"
	page.ApprovalStatus = "approved"
	page.ApprovalReason = &reason
	page.TermsReviewedAt = &now
	if e := s.store.CreateSource(context.Background(), page); e != nil {
		t.Fatal(e)
	}
	if !publisherRunnable(page) || sourceRunnable(page) {
		t.Fatal("exact page must be verification-only")
	}
	expectOriginal = true
	w = businessPost(t, s.handleCreatePipeline, pipelineRequest{OpportunityID: id, Auditor: audit.Name, Assessor: assess.Name, Confirm: true})
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	run = decodePipeline(t, w.Body.Bytes())
	if run.Status != "completed" || len(run.Items) != 1 || run.Items[0].OriginalStatus != "retrieved" || run.Items[0].OriginalEvidenceID == "" || auditCalls != 2 || assessCalls != 2 || fetchCalls != 1 {
		t.Fatal("approved chain failed", run)
	}
	o, e := s.store.GetOpportunity(context.Background(), id)
	if e != nil || o.Status != domain.OpportunityStatusCandidate || len(o.SourceEvidenceIDs) != 2 {
		t.Fatal("status changed or original not attached", e)
	}
	history, e := s.store.ListPipelineRuns(context.Background(), 10, 0)
	if e != nil || len(history) != 2 || history[0].RunID != run.RunID {
		t.Fatal("pipeline history not persisted", e)
	}
	// Repeated retrieval is quota-blocked, not allowed by a successful previous run.
	expectOriginal = false
	w = businessPost(t, s.handleCreatePipeline, pipelineRequest{OpportunityID: id, Auditor: audit.Name, Assessor: assess.Name, Confirm: true})
	if w.Code != 201 || fetchCalls != 1 || decodePipeline(t, w.Body.Bytes()).Items[0].OriginalStatus != "blocked" {
		t.Fatal("original quota bypass")
	}
}
func TestPipelineRequiresConsentAndStopsAfterAuditFailure(t *testing.T) {
	s := testServer(t)
	defer s.store.Close()
	fakeBusinessServices(s)
	audit := createBusinessFixture(t, s, "auditor", "Audit", "fixture", "Audit")
	assess := createBusinessFixture(t, s, "assessor", "Fit", "fixture", "Assess")
	src := approvedRSSSource(t, s)
	ev := &domain.SourceEvidence{SourceID: src.SourceID, CanonicalURL: "https://example.com/no-permission", Publisher: "Synthetic", ObservedAt: time.Now().UTC(), RetrievalStatus: "feed_observed", Facts: []domain.EvidenceFact{{FieldPath: "title", Value: "Synthetic", ExtractionMethod: "fixture"}}}
	if e := s.store.CreateSourceEvidence(context.Background(), ev); e != nil {
		t.Fatal(e)
	}
	o := &domain.Opportunity{Title: "Synthetic", Summary: "Synthetic", OpportunityType: "unverified_feed_notice", Status: domain.OpportunityStatusCandidate, DemandEvidenceType: domain.DemandEvidenceUnknown, SourceEvidenceIDs: []string{ev.EvidenceID}}
	if e := s.store.CreateOpportunity(context.Background(), o); e != nil {
		t.Fatal(e)
	}
	calls := 0
	s.businessAgents.complete = func(ctx context.Context, d agents.AgentDef, m []backend.Message) (*backend.ChatResponse, error) {
		calls++
		if d.Name != audit.Name {
			t.Fatal("assessor ran after failed audit")
		}
		return &backend.ChatResponse{Content: "invalid tool response", ToolCalls: []backend.ToolCall{{}}}, nil
	}
	req := pipelineRequest{OpportunityID: o.OpportunityID, Auditor: audit.Name, Assessor: assess.Name}
	if w := businessPost(t, s.handleCreatePipeline, req); w.Code != 400 || calls != 0 {
		t.Fatal("consent bypass")
	}
	req.Confirm = true
	w := businessPost(t, s.handleCreatePipeline, req)
	if w.Code != 201 {
		t.Fatal(w.Code)
	}
	r := decodePipeline(t, w.Body.Bytes())
	if calls != 1 || r.Status != "partial" || r.Items[0].AuditStatus != "failed" || r.Items[0].AssessmentStatus != "skipped" {
		t.Fatal("audit failure not propagated", r)
	}
}
