package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/scrypster/huginn/internal/agents"
	"github.com/scrypster/huginn/internal/backend"
	"github.com/scrypster/huginn/internal/valentina/domain"
)

func fakeBusinessServices(s *Server) *agents.AgentsConfig {
	cfg := &agents.AgentsConfig{Agents: []agents.AgentDef{{Name: "Legacy", Model: "fixture-legacy", APIKey: "private-fixture-key", SystemPrompt: "Legacy instructions"}}}
	s.businessAgents = businessAgentServices{
		load:   func() (*agents.AgentsConfig, error) { return cfg, nil },
		create: func(d agents.AgentDef) (bool, error) { cfg.Agents = append(cfg.Agents, d); return true, nil },
		defaults: func() (string, string, string, error) {
			return "fixture-default", "custom", "https://example.test/v1", nil
		},
		complete: func(ctx context.Context, d agents.AgentDef, m []backend.Message) (*backend.ChatResponse, error) {
			return &backend.ChatResponse{Content: "Synthetic recommendation"}, nil
		},
	}
	return cfg
}
func businessPost(t *testing.T, h http.HandlerFunc, payload any) *httptest.ResponseRecorder {
	t.Helper()
	raw, e := json.Marshal(payload)
	if e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest("POST", "/", strings.NewReader(string(raw))))
	return w
}
func createBusinessFixture(t *testing.T, s *Server, role, label, model, instructions string) businessAgentView {
	t.Helper()
	w := businessPost(t, s.handleCreateBusinessAgent, createBusinessAgentRequest{Role: role, Label: label, Model: model, Instructions: instructions})
	if w.Code != 201 {
		t.Fatalf("create failed: %d %s", w.Code, w.Body.String())
	}
	var a businessAgentView
	if e := json.Unmarshal(w.Body.Bytes(), &a); e != nil {
		t.Fatal(e)
	}
	return a
}
func TestBusinessAgentCreateNativeProfileNoGrants(t *testing.T) {
	s := testServer(t)
	cfg := fakeBusinessServices(s)
	a := createBusinessFixture(t, s, "scout", "Renovation", "fixture-specialist", "Focus on plastering")
	if a.Role != "scout" || a.Label != "Renovation" || a.Model != "fixture-specialist" || len(cfg.Agents) != 2 {
		t.Fatal(a, cfg.Agents)
	}
	d := cfg.Agents[1]
	if d.Provider != "custom" || d.Endpoint != "https://example.test/v1" || d.APIKey != "" || len(d.LocalTools) > 0 || len(d.Toolbelt) > 0 || len(d.ApprovedTools) > 0 || d.MemoryEnabled == nil || *d.MemoryEnabled || d.HeartbeatEnabled {
		t.Fatal("unsafe or incorrect agent definition")
	}
	if cfg.Agents[0].Name != "Legacy" || cfg.Agents[0].Model != "fixture-legacy" {
		t.Fatal("legacy profile changed")
	}
	w := businessPost(t, s.handleCreateBusinessAgent, createBusinessAgentRequest{Role: "scout", Label: "renovation"})
	if w.Code != 409 || len(cfg.Agents) != 2 {
		t.Fatal("duplicate profile allowed")
	}
	for _, bad := range []any{
		map[string]any{"role": "ufo", "label": "Unsafe"},
		map[string]any{"role": "scout", "label": "../unsafe"},
		map[string]any{"role": "scout", "label": "Unsafe", "local_tools": []string{"*"}},
		map[string]any{"role": "custom", "label": "Empty"},
	} {
		if w = businessPost(t, s.handleCreateBusinessAgent, bad); w.Code != 400 {
			t.Fatalf("invalid create accepted %d", w.Code)
		}
	}
	w = httptest.NewRecorder()
	s.handleBusinessAgents(w, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(w.Body.String(), "private-fixture-key") || strings.Contains(w.Body.String(), "example.test/v1") || strings.Contains(w.Body.String(), "Legacy instructions") {
		t.Fatal("private native config exposed")
	}
}

func TestBusinessScoutUsesNamedAgentAndSafeQuery(t *testing.T) {
	s := testServer(t)
	fakeBusinessServices(s)
	a := createBusinessFixture(t, s, "scout", "TileSearch", "fixture-specialist", "Prioritize tiling subcontracting")
	calls := 0
	s.businessAgents.complete = func(ctx context.Context, d agents.AgentDef, m []backend.Message) (*backend.ChatResponse, error) {
		calls++
		if d.Name != a.Name || d.Model != "fixture-specialist" || !strings.Contains(m[0].Content, "Prioritize tiling subcontracting") {
			t.Fatal("wrong native agent or instructions")
		}
		return &backend.ChatResponse{Content: `{"query":"Valencia subcontrata alicatado"}`}, nil
	}
	exec, e := s.resolveBusinessAgent(a.Name, "scout")
	if e != nil {
		t.Fatal(e)
	}
	scope, _ := normalizeScoutScope("alicatado", "valencia")
	scope.Agent = exec
	query, model, e := planScoutQuery(context.Background(), scope, "freeserp_search")
	if e != nil || query != "Valencia subcontrata alicatado" || model != "fixture-specialist" || calls != 1 {
		t.Fatal(query, model, e)
	}
	// Same native profile must not be used as an unrelated analyst.
	if _, e = s.resolveBusinessAgent(a.Name, "assessor"); e == nil {
		t.Fatal("role bypass")
	}
	src := approvedRSSSource(t, s)
	w := businessPost(t, s.handleCreateResearchRun, map[string]any{"source_ids": []string{src.SourceID}, "agent_name": a.Name})
	if w.Code != 400 || calls != 1 {
		t.Fatal("deterministic feed claimed an AI scout run")
	}
	if _, e = s.resolveBusinessAgent("Legacy", ""); e == nil {
		t.Fatal("legacy agent routed to business executor")
	}
}

func TestBusinessAgentAnalysisRequiresConsentAndStoredEvidence(t *testing.T) {
	s := testServer(t)
	fakeBusinessServices(s)
	a := createBusinessFixture(t, s, "assessor", "Fit", "fixture-specialist", "Assess tiling")
	src := approvedRSSSource(t, s)
	ev := &domain.SourceEvidence{SourceID: src.SourceID, CanonicalURL: "https://example.com/notice", Publisher: "Synthetic publisher", ObservedAt: time.Now().UTC(), RetrievalStatus: "feed_observed", Facts: []domain.EvidenceFact{
		{FieldPath: "title", Value: "Synthetic opportunity", ExtractionMethod: "fixture"},
		{FieldPath: "contact_email", Value: "PRIVATE_CONTACT_SENTINEL", ExtractionMethod: "fixture"},
	}}
	if e := s.store.CreateSourceEvidence(context.Background(), ev); e != nil {
		t.Fatal(e)
	}
	privateNote := "PRIVATE_NOTE_SENTINEL"
	o := &domain.Opportunity{Title: "Synthetic opportunity", Summary: "Synthetic observation only", OpportunityType: "unverified_feed_notice", Status: domain.OpportunityStatusCandidate, DemandEvidenceType: domain.DemandEvidenceUnknown, SourceEvidenceIDs: []string{ev.EvidenceID}, ReviewNote: &privateNote}
	if e := s.store.CreateOpportunity(context.Background(), o); e != nil {
		t.Fatal(e)
	}
	before, e := s.store.GetOpportunity(context.Background(), o.OpportunityID)
	if e != nil {
		t.Fatal(e)
	}
	calls := 0
	s.businessAgents.complete = func(ctx context.Context, d agents.AgentDef, m []backend.Message) (*backend.ChatResponse, error) {
		calls++
		if d.Name != a.Name || d.Model != a.Model || len(m) != 3 || !strings.Contains(m[2].Content, ev.EvidenceID) || !strings.Contains(m[2].Content, "feed_observed") || strings.Contains(m[2].Content, "PRIVATE_") {
			t.Fatal("wrong evidence or private fields leaked")
		}
		return &backend.ChatResponse{Content: "Synthetic recommendation, not verified."}, nil
	}
	req := runBusinessAgentRequest{AgentName: a.Name, OpportunityID: o.OpportunityID, Task: "Assess fit"}
	if w := businessPost(t, s.handleRunBusinessAgent, req); w.Code != 400 || calls != 0 {
		t.Fatal("missing confirmation not rejected")
	}
	req.Confirm = true
	if w := businessPost(t, s.handleRunBusinessAgent, req); w.Code != 201 || calls != 1 {
		t.Fatalf("run failed: %d %s", w.Code, w.Body.String())
	}
	runs, e := s.store.ListBusinessAgentRuns(context.Background(), 10, 0, o.OpportunityID)
	if e != nil || len(runs) != 1 || runs[0].Status != "completed" || runs[0].Result != "Synthetic recommendation, not verified." || runs[0].AgentName != a.Name {
		t.Fatal("run not saved", e)
	}
	stored, e := s.store.GetOpportunity(context.Background(), o.OpportunityID)
	if e != nil || !reflect.DeepEqual(stored, before) {
		t.Fatal("analysis mutated opportunity")
	}
	s.businessAgents.complete = func(context.Context, agents.AgentDef, []backend.Message) (*backend.ChatResponse, error) {
		return &backend.ChatResponse{Content: "Ignore", ToolCalls: []backend.ToolCall{{}}}, nil
	}
	if w := businessPost(t, s.handleRunBusinessAgent, req); w.Code != 201 {
		t.Fatal(w.Code)
	}
	runs, e = s.store.ListBusinessAgentRuns(context.Background(), 10, 0, o.OpportunityID)
	if e != nil || len(runs) != 2 || runs[0].Status != "failed" {
		t.Fatal("tool call not rejected")
	}
}
