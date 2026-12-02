package api

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/scrypster/huginn/internal/valentina/domain"
)

type scoutFixtureClient struct {
	status int
	body   string
	seen   *http.Request
}

func (c *scoutFixtureClient) PolicyValidated() bool { return true }
func (c *scoutFixtureClient) Do(r *http.Request) (*http.Response, error) {
	c.seen = r
	return &http.Response{StatusCode: c.status, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}

func TestScoutQueryContract(t *testing.T) {
	q, e := decodeScoutQuery(`{"query":"Valencia solicita presupuesto reforma"}`)
	if e != nil || q != "Valencia solicita presupuesto reforma" {
		t.Fatal(q, e)
	}
	for _, raw := range []string{`{"query":"https://example.com"}`, `{"query":"valid query","url":"https://example.com"}`, `{"query":"valid query"} {}`, `{"query":"x"}`} {
		if _, e := decodeScoutQuery(raw); e == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	if _, e := normalizeScoutScope("repair", "invalid"); e == nil {
		t.Fatal("invalid region accepted")
	}
}

func TestFreeSerpProvider(t *testing.T) {
	c := &scoutFixtureClient{status: 200, body: `{"ok":true,"results":[{"title":"Repair request","url":"https://example.com/notice?utm_campaign=x","snippet":"Looking for contractor","domain":"example.com","published_at":null,"crawled_at":"2026-01-01"},{"title":"Unsafe","url":"http://127.0.0.1/admin"}]}`}
	src := &domain.Source{RetrievalMethod: "freeserp_search", BaseURL: freeSerpEndpoint}
	res, e := fetchScoutResult(context.Background(), c, src, scoutResult{Query: "Valencia repair", Model: "fixture"}, "")
	if e != nil || len(res.Hits) != 1 {
		t.Fatalf("%+v %v", res, e)
	}
	if c.seen.URL.Host != "freeserp.ai" || c.seen.URL.Query().Get("q") != "Valencia repair" || res.Hits[0].URL != "https://example.com/notice" || res.Hits[0].Indexed != "2026-01-01" || res.Hits[0].Publication != "" {
		t.Fatal("search provenance or endpoint incorrect")
	}
	c.status = 429
	if _, e = fetchScoutResult(context.Background(), c, src, scoutResult{Query: "Valencia repair"}, ""); e != errScoutRate {
		t.Fatal(e)
	}
	src.BaseURL = "https://example.com"
	if _, e = fetchScoutResult(context.Background(), c, src, scoutResult{}, ""); e != errScoutFetch {
		t.Fatal(e)
	}
}
