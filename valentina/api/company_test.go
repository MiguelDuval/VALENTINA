package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/scrypster/huginn/internal/valentina/domain"
)

func TestCompanyRegistrationAndDuplicate(t *testing.T) {
	s := testServer(t)
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.handleCreateCompany(w, httptest.NewRequest(http.MethodPost, "/api/v1/valentina/companies", strings.NewReader(body)))
		return w
	}
	for _, bad := range []string{`{"name":" "}`, `{"name":"Company","website":"javascript:alert(1)"}`, `{"name":"Company","website":"https://user:pass@example.com/"}`, `{"name":"Company","location":{"country_code":"ESP"}}`} {
		if w := post(bad); w.Code != 400 {
			t.Fatalf("expected 400 got %d", w.Code)
		}
	}
	w := post(`{"name":"  Synthetic Company  ","website":"https://EXAMPLE.com/path","industry_tags":["Renovation","renovation",""],"location":{"municipality":"Valencia","country_code":"es"},"notes":"Synthetic company notes"}`)
	if w.Code != 201 {
		t.Fatalf("create failed: %d %s", w.Code, w.Body.String())
	}
	var c domain.Company
	if e := json.Unmarshal(w.Body.Bytes(), &c); e != nil {
		t.Fatal(e)
	}
	if c.Name != "Synthetic Company" || c.CompanyID == "" || c.Domain == nil || *c.Domain != "example.com" || len(c.IndustryTags) != 1 || *c.Location.CountryCode != "ES" {
		t.Fatalf("normalization failed: %+v", c)
	}
	if w = post(`{"name":"synthetic company"}`); w.Code != 409 {
		t.Fatalf("expected duplicate 409 got %d", w.Code)
	}
	persisted, e := s.store.GetCompany(context.Background(), c.CompanyID)
	if e != nil || persisted.Notes == nil || *persisted.Notes != "Synthetic company notes" {
		t.Fatal("company not persisted", e)
	}
	leadBody, _ := json.Marshal(map[string]interface{}{"request_summary": "Synthetic lead", "inbound_channel": "manual", "company_id": c.CompanyID, "privacy_notice": true})
	w = httptest.NewRecorder()
	s.handleCreateLead(w, httptest.NewRequest(http.MethodPost, "/api/v1/valentina/leads", strings.NewReader(string(leadBody))))
	if w.Code != 201 {
		t.Fatalf("company link failed: %d", w.Code)
	}
	var lead domain.InboundLead
	if e = json.Unmarshal(w.Body.Bytes(), &lead); e != nil {
		t.Fatal(e)
	}
	stored, e := s.store.GetInboundLead(context.Background(), lead.LeadID)
	if e != nil || stored.CompanyID == nil || *stored.CompanyID != c.CompanyID {
		t.Fatal("company linkage lost", e)
	}
}

func TestLeadServerPaginationAndFilter(t *testing.T) {
	s := testServer(t)
	for i := 0; i < 27; i++ {
		st := domain.InboundLeadStatusNew
		if i%2 == 0 {
			st = domain.InboundLeadStatusTriage
		}
		if e := s.store.CreateInboundLead(context.Background(), &domain.InboundLead{RequestSummary: "Synthetic", InboundChannel: "manual", Status: st}); e != nil {
			t.Fatal(e)
		}
	}
	type result struct {
		Leads   []domain.InboundLead `json:"leads"`
		Count   int                  `json:"count"`
		HasMore bool                 `json:"has_more"`
	}
	list := func(q string) result {
		w := httptest.NewRecorder()
		s.handleListLeads(w, httptest.NewRequest(http.MethodGet, "/api/v1/valentina/leads?"+q, nil))
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		var r result
		if e := json.Unmarshal(w.Body.Bytes(), &r); e != nil {
			t.Fatal(e)
		}
		return r
	}
	a, b := list("limit=25&offset=0"), list("limit=25&offset=25")
	if a.Count != 25 || !a.HasMore || b.Count != 2 || b.HasMore {
		t.Fatal("pagination contract failed")
	}
	ids := map[string]bool{}
	for _, l := range append(a.Leads, b.Leads...) {
		if ids[l.LeadID] {
			t.Fatal("duplicate page item")
		}
		ids[l.LeadID] = true
	}
	c := list("status=triage&limit=10&offset=10")
	if c.Count != 4 || c.HasMore {
		t.Fatal("filter must precede pagination")
	}
	for _, l := range c.Leads {
		if l.Status != domain.InboundLeadStatusTriage {
			t.Fatal("incorrect status")
		}
	}
}
