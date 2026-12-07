package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/scrypster/huginn/internal/backend"
	"github.com/scrypster/huginn/internal/config"
	"github.com/scrypster/huginn/internal/secrets"
	"github.com/scrypster/huginn/internal/valentina/domain"
	"github.com/scrypster/huginn/internal/valentina/sourceadapter"
)

const (
	tedEndpoint      = "https://api.ted.europa.eu/v3/notices/search"
	gdeltEndpoint    = "https://api.gdeltproject.org/api/v2/doc/doc"
	braveEndpoint    = "https://api.search.brave.com/res/v1/web/search"
	freeSerpEndpoint = "https://freeserp.ai/api.php"
)

var (
	errScoutModel      = errors.New("AI query planning unavailable")
	errScoutRate       = errors.New("provider rate limited (429)")
	errScoutCredential = errors.New("search provider credential missing")
	errScoutFetch      = errors.New("search provider request failed")
	errScoutParse      = errors.New("search provider response invalid")
)

type scoutScope struct {
	Services, Region string
	Agent            *businessAgentExecution
	CreatedIDs       *[]string
}

func normalizeScoutScope(services, region string) (scoutScope, error) {
	services = strings.TrimSpace(services)
	if services == "" {
		services = "reformas, rehabilitación, albañilería, pintura, instalaciones y pequeñas obras"
	}
	if region == "" {
		region = "valencia"
	}
	if len([]rune(services)) > 200 || strings.IndexFunc(services, unicode.IsControl) >= 0 {
		return scoutScope{}, errors.New("invalid services")
	}
	switch region {
	case "valencia", "comunitat", "spain":
	default:
		return scoutScope{}, errors.New("invalid region")
	}
	return scoutScope{Services: services, Region: region}, nil
}

func searchEndpoint(method string) string {
	switch method {
	case "ted_search":
		return tedEndpoint
	case "gdelt_search":
		return gdeltEndpoint
	case "brave_search":
		return braveEndpoint
	case "freeserp_search":
		return freeSerpEndpoint
	}
	return ""
}

func prepareSearchSource(src *domain.Source, method, endpoint string) error {
	if src.SourceType != "official_api" || strings.TrimSpace(src.BaseURL) != endpoint || src.AuthenticationRequired || src.CredentialReference != nil || src.TermsURL == nil {
		return errors.New("search provider must use its fixed official endpoint and separate credential store")
	}
	if _, err := publicSourceURL(*src.TermsURL); err != nil {
		return errors.New("valid HTTPS terms URL required")
	}
	u, _ := url.Parse(endpoint)
	src.BaseURL = endpoint
	src.RetrievalMethod = method
	src.AllowedHosts = []string{u.Hostname()}
	src.AllowedPathPrefixes = []string{u.Path}
	src.AllowedFields = []string{"title", "url", "description", "provider_query", "observed_at", "publication_date", "region", "cpv"}
	src.ProhibitedFields = []string{"credentials", "private_data"}
	return validateSearchLimits(src.RateLimits)
}
func validateSearchLimits(l domain.SourceRateLimits) error {
	if domain.ValidateResearchLimits(l) != nil || l.MaxParallelRequests != 1 || l.DailyRequestLimit == nil || *l.DailyRequestLimit > 24 || l.MinimumIntervalSeconds < 60 || l.TimeoutSeconds > 60 || l.MaxResponseBytes > 8*1024*1024 {
		return errors.New("search provider limits invalid")
	}
	return nil
}
func searchSourceReason(src *domain.Source, endpoint string) string {
	u, _ := url.Parse(endpoint)
	if src.SourceType != "official_api" || src.BaseURL != endpoint || src.CredentialReference != nil ||
		len(src.AllowedHosts) != 1 || src.AllowedHosts[0] != u.Hostname() || len(src.AllowedPathPrefixes) != 1 || src.AllowedPathPrefixes[0] != u.Path ||
		validateSearchLimits(src.RateLimits) != nil {
		return "Некорректная конфигурация поискового провайдера"
	}
	if src.RetrievalMethod == "brave_search" {
		c, e := config.Load()
		if e != nil || strings.TrimSpace(c.BraveAPIKey) == "" {
			return "Brave Search: добавьте отдельный API-ключ в настройках источников"
		}
	}
	return ""
}
func (s *Server) handleScoutStatus(w http.ResponseWriter, r *http.Request) {
	c, e := config.Load()
	if e != nil {
		writeJSON(w, 200, map[string]interface{}{"model_configured": false, "brave_configured": false})
		return
	}
	writeJSON(w, 200, map[string]interface{}{"model": c.ReasonerModel, "model_configured": c.ReasonerModel != "", "brave_configured": strings.TrimSpace(c.BraveAPIKey) != ""})
}
func scoutSafeError(err error) string {
	for _, e := range []error{errScoutModel, errScoutRate, errScoutCredential, errScoutParse, errScoutFetch} {
		if errors.Is(err, e) {
			return e.Error()
		}
	}
	return "search failed"
}

// The model can produce a search string, never a URL, credentials, executable
// action, evidence, approval or new source. Only deterministic code talks to the
// fixed registered search endpoints. No tools or source text are sent to it.
func planScoutQuery(ctx context.Context, scope scoutScope, method string) (string, string, error) {
	modelCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	region := map[string]string{"valencia": "Valencia province, Spain", "comunitat": "Comunitat Valenciana, Spain", "spain": "Spain"}[scope.Region]
	instructions := "Return ONLY a JSON object with a query string named query. You are a read-only renovation business opportunity scout. Construct one targeted search query in Spanish or Valencian, with actual geographic name, for recent requests for quotes, subcontracting, local renovation and finishing or planned building projects. Do not invent URLs, results, clients or facts. No markdown. No tools. Max 150 characters."
	if method == "gdelt_search" {
		instructions += " This is GDELT DOC news search; use a simple geographic keyword and a parenthesized OR list of 2-4 relevant terms. No website operators, no date or language operators. News are indirect signals only."
	}
	if method == "brave_search" || method == "freeserp_search" {
		instructions += " This is general web search; target actual requests for contractors or quotes, public subcontracting calls or planned works, not listings of competing service providers. Use concise natural search terms."
	}
	messages := []backend.Message{{Role: "system", Content: instructions}, {Role: "user", Content: "Services: " + scope.Services + "\nRegion: " + region}}
	var resp *backend.ChatResponse
	var model string
	var e error
	if scope.Agent != nil {
		model = scope.Agent.Def.Model
		// Native agent instructions are operator data and cannot change the
		// fixed JSON query contract, tool visibility or the approved source.
		messages[0].Content += "\nOperator-defined specialist objective (subject to the above constraints):\n" + scope.Agent.Def.SystemPrompt
		resp, e = scope.Agent.Complete(modelCtx, messages)
	} else {
		c, err := config.Load()
		if err != nil || c.ReasonerModel == "" {
			return "", "", errScoutModel
		}
		provider := c.Backend.Provider
		if provider == "" {
			provider = c.Backend.Type
		}
		b, err := backend.NewFromConfig(provider, c.Backend.Endpoint, c.Backend.APIKey, c.ReasonerModel)
		if err != nil {
			return "", "", errScoutModel
		}
		model = c.ReasonerModel
		resp, e = b.ChatCompletion(modelCtx, backend.ChatRequest{Model: model, Messages: messages})
	}
	if e != nil || resp == nil || len(resp.ToolCalls) > 0 || len(resp.ParseErrors) > 0 || resp.DoneReason == "tool_calls" {
		return "", "", errScoutModel
	}
	query, e := decodeScoutQuery(resp.Content)
	if e != nil {
		return "", "", errScoutModel
	}
	return query, model, nil
}
func decodeScoutQuery(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```json") && strings.HasSuffix(raw, "```") {
		raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(raw, "```json"), "```"))
	}
	var v struct {
		Query string `json:"query"`
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if len(raw) > 2048 || dec.Decode(&v) != nil {
		return "", errScoutModel
	}
	var extra interface{}
	if dec.Decode(&extra) != io.EOF {
		return "", errScoutModel
	}
	q := strings.TrimSpace(v.Query)
	if len([]rune(q)) < 4 || len([]rune(q)) > 200 || strings.IndexFunc(q, unicode.IsControl) >= 0 || strings.Contains(q, "://") {
		return "", errScoutModel
	}
	return q, nil
}

type scoutHit struct {
	Title, URL, Summary, Publisher string
	Region                         string
	CPV                            []string
	Publication, Deadline, Indexed string
	Tender                         bool
}
type scoutResult struct {
	Agent                 string
	Hits                  []scoutHit
	Query, Model, Locator string
	ObservedAt            time.Time
}

func searchApprovedProvider(ctx context.Context, src *domain.Source, scope scoutScope) (scoutResult, error) {
	if !sourceRunnable(src) || searchEndpoint(src.RetrievalMethod) == "" {
		return scoutResult{}, errScoutFetch
	}
	client, e := approvedSourceClient(src)
	if e != nil {
		return scoutResult{}, errScoutFetch
	}
	method := src.RetrievalMethod
	var result scoutResult
	var key string
	if method == "brave_search" {
		c, e := config.Load()
		if e != nil {
			return result, errScoutCredential
		}
		key, e = secrets.Default().Resolve(c.BraveAPIKey)
		if e != nil || key == "" {
			return result, errScoutCredential
		}
	}
	if method == "ted_search" {
		result.Query = tedQuery(scope, time.Now().UTC())
		result.Model = "structured TED filter"
	} else {
		result.Query, result.Model, e = planScoutQuery(ctx, scope, method)
		if scope.Agent != nil {
			result.Agent = scope.Agent.Def.Name
		}
		if e != nil {
			return result, e
		}
	}
	return fetchScoutResult(ctx, client, src, result, key)
}

func tedQuery(scope scoutScope, now time.Time) string {
	// Only deterministic enum values can enter TED's query language. No LLM
	// text is interpreted as query operators on this official API.
	geo := map[string]string{"valencia": "RC = ES523", "comunitat": "(RC = ES521 OR RC = ES522 OR RC = ES523)", "spain": "RC = ESP"}[scope.Region]
	return geo + " AND PC = 45000000 AND notice-type = cn-standard AND PD >= " + now.AddDate(0, 0, -45).Format("20060102")
}
func fetchScoutResult(ctx context.Context, client sourceadapter.HTTPClient, src *domain.Source, result scoutResult, key string) (scoutResult, error) {
	if client == nil || !client.PolicyValidated() || searchEndpoint(src.RetrievalMethod) == "" || src.BaseURL != searchEndpoint(src.RetrievalMethod) {
		return result, errScoutFetch
	}
	u, _ := url.Parse(src.BaseURL)
	var body io.Reader
	method := "GET"
	switch src.RetrievalMethod {
	case "ted_search":
		method = "POST"
		payload := map[string]interface{}{"query": result.Query, "fields": []string{"publication-number", "notice-title", "publication-date", "place-of-performance", "classification-cpv", "notice-type", "deadline-receipt-tender-date-lot"}, "page": 1, "limit": 25, "scope": "ACTIVE", "paginationMode": "PAGE_NUMBER"}
		raw, _ := json.Marshal(payload)
		body = bytes.NewReader(raw)
	case "gdelt_search":
		q := u.Query()
		q.Set("query", result.Query)
		q.Set("mode", "artlist")
		q.Set("format", "json")
		q.Set("maxrecords", "25")
		q.Set("timespan", "30d")
		q.Set("sort", "datedesc")
		u.RawQuery = q.Encode()
	case "freeserp_search":
		q := u.Query()
		q.Set("index", "web")
		q.Set("q", result.Query)
		q.Set("size", "10")
		q.Set("lang", "es")
		u.RawQuery = q.Encode()
	case "brave_search":
		if key == "" {
			return result, errScoutCredential
		}
		q := u.Query()
		q.Set("q", result.Query)
		q.Set("count", "10")
		q.Set("country", "ES")
		q.Set("search_lang", "es")
		u.RawQuery = q.Encode()
	}
	req, e := http.NewRequestWithContext(ctx, method, u.String(), body)
	if e != nil {
		return result, errScoutFetch
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "VALENTINA/1.0 (local opportunity research)")
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("X-Subscription-Token", key)
	}
	resp, e := client.Do(req)
	if e != nil {
		return result, errScoutFetch
	}
	defer resp.Body.Close()
	if resp.StatusCode == 429 {
		return result, errScoutRate
	}
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return result, errScoutCredential
	}
	if resp.StatusCode != 200 {
		return result, errScoutFetch
	}
	mt, _, e := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if e != nil || mt != "application/json" {
		return result, errScoutParse
	}
	// Gateway enforces the registered byte limit; also bound parser memory.
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024+1))
	if e != nil || len(raw) > 8*1024*1024 {
		return result, errScoutParse
	}
	result.Hits, e = parseScoutHits(src.RetrievalMethod, raw)
	if e != nil {
		return result, errScoutParse
	}
	result.Locator = u.String()
	if src.RetrievalMethod == "ted_search" {
		result.Locator = tedEndpoint
	}
	result.ObservedAt = time.Now().UTC()
	return result, nil
}

var noticeID = regexp.MustCompile("^[0-9]{1,10}-[0-9]{4}$")

func parseScoutHits(method string, raw []byte) ([]scoutHit, error) {
	var out []scoutHit
	switch method {
	case "ted_search":
		var r struct {
			Notices []struct {
				Number      string            `json:"publication-number"`
				Title       map[string]string `json:"notice-title"`
				Regions     []string          `json:"place-of-performance"`
				CPV         []string          `json:"classification-cpv"`
				Type        string            `json:"notice-type"`
				Publication string            `json:"publication-date"`
				Deadlines   []string          `json:"deadline-receipt-tender-date-lot"`
				Links       struct {
					HTML map[string]string `json:"html"`
				} `json:"links"`
			} `json:"notices"`
		}
		if json.Unmarshal(raw, &r) != nil || r.Notices == nil {
			return nil, errScoutParse
		}
		for _, n := range r.Notices {
			if n.Type != "cn-standard" || !noticeID.MatchString(n.Number) {
				continue
			}
			title := n.Title["spa"]
			if title == "" {
				title = n.Title["eng"]
			}
			link := n.Links.HTML["SPA"]
			if link == "" {
				link = n.Links.HTML["ENG"]
			}
			var region string
			for _, code := range n.Regions {
				switch code {
				case "ES523":
					region = "Valencia"
				case "ES521":
					if region == "" {
						region = "Alicante"
					}
				case "ES522":
					if region == "" {
						region = "Castellón"
					}
				}
			}
			deadline := ""
			if len(n.Deadlines) > 0 {
				deadline = strings.Join(n.Deadlines, ", ")
			}
			out = append(out, scoutHit{Title: title, URL: link, Summary: "Publicado en TED. Verificar condiciones, plazo y tamaño del contrato en el anuncio original.", Publisher: "Tenders Electronic Daily (TED)", Region: region, CPV: n.CPV, Publication: n.Publication, Deadline: deadline, Tender: true})
		}
	case "gdelt_search":
		var r struct {
			Articles []struct {
				Title  string `json:"title"`
				URL    string `json:"url"`
				Domain string `json:"domain"`
				Seen   string `json:"seendate"`
			} `json:"articles"`
		}
		if json.Unmarshal(raw, &r) != nil || r.Articles == nil {
			return nil, errScoutParse
		}
		for _, a := range r.Articles {
			out = append(out, scoutHit{Title: a.Title, URL: a.URL, Summary: "Индекс новостей GDELT; материал издателя не проверен.", Publisher: a.Domain, Indexed: a.Seen})
		}
	case "freeserp_search":
		var r struct {
			OK      bool `json:"ok"`
			Results []struct {
				Title     string `json:"title"`
				URL       string `json:"url"`
				Snippet   string `json:"snippet"`
				Domain    string `json:"domain"`
				Published string `json:"published_at"`
				Crawled   string `json:"crawled_at"`
			} `json:"results"`
		}
		if json.Unmarshal(raw, &r) != nil || !r.OK || r.Results == nil {
			return nil, errScoutParse
		}
		for _, a := range r.Results {
			out = append(out, scoutHit{Title: a.Title, URL: a.URL, Summary: a.Snippet, Publisher: a.Domain, Publication: a.Published, Indexed: a.Crawled})
		}
	case "brave_search":
		var r struct {
			Web *struct {
				Results []struct{ Title, URL, Description string } `json:"results"`
			} `json:"web"`
		}
		if json.Unmarshal(raw, &r) != nil || r.Web == nil {
			return nil, errScoutParse
		}
		for _, a := range r.Web.Results {
			out = append(out, scoutHit{Title: a.Title, URL: a.URL, Summary: a.Description, Publisher: "Brave Search"})
		}
	default:
		return nil, errScoutParse
	}
	// No links are fetched or accepted as permission. Sanitize for rendering;
	// preserve returned HTTPS URLs only and remove obvious tracking parameters.
	clean := make([]scoutHit, 0, 25)
	for _, h := range out {
		if len(clean) >= 25 {
			break
		}
		u, e := publicSourceURL(strings.TrimSpace(h.URL))
		if e != nil {
			continue
		}
		u.Fragment = ""
		q := u.Query()
		for k := range q {
			if strings.HasPrefix(strings.ToLower(k), "utm_") || k == "fbclid" || k == "gclid" {
				q.Del(k)
			}
		}
		u.RawQuery = q.Encode()
		h.URL = u.String()
		h.Title = boundedText(h.Title, 600)
		h.Summary = boundedText(h.Summary, 1600)
		h.Publisher = boundedText(h.Publisher, 250)
		if h.Title == "" {
			continue
		}
		if h.Summary == "" {
			h.Summary = h.Title
		}
		if h.Publisher == "" {
			h.Publisher = u.Hostname()
		}
		clean = append(clean, h)
	}
	return clean, nil
}
func boundedText(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	rs := []rune(s)
	if len(rs) > n {
		return string(rs[:n])
	}
	return s
}

func (s *Server) persistScoutHits(ctx context.Context, src *domain.Source, result scoutResult, created ...*[]string) (int, int, error) {
	n, d := 0, 0
	for _, h := range result.Hits {
		if ctx.Err() != nil {
			return n, d, ctx.Err()
		}
		duplicate, e := s.store.HasSourceEvidence(ctx, src.SourceID, h.URL)
		if e != nil {
			return n, d, e
		}
		n++
		if duplicate {
			d++
			continue
		}
		locator := result.Locator
		note := "Наблюдение поискового индекса. Оригинал и актуальность не проверены; это не подтверждённая заявка."
		typ := "unverified_search_hit"
		demand := domain.DemandEvidenceUnknown
		if src.RetrievalMethod == "gdelt_search" {
			note = "Источник индекса: The GDELT Project (https://www.gdeltproject.org/). Новостной сигнал, не подтверждённый заказ."
			typ = "unverified_news_signal"
			demand = domain.DemandEvidenceEarlyDemandSignal
		}
		if h.Tender {
			note = "Официальный поисковый индекс TED; извлечены опубликованные данные. Условия и актуальность оригинала требуют проверки."
			typ = "unverified_ted_notice"
			demand = domain.DemandEvidencePublicTender
		}
		method := src.RetrievalMethod
		hash := sha256.Sum256([]byte(h.Title + "\n" + h.Summary))
		digest := hex.EncodeToString(hash[:])
		facts := []domain.EvidenceFact{
			{FieldPath: "title", Value: h.Title, ExtractionMethod: method, EvidenceLocator: &locator},
			{FieldPath: "search_query", Value: result.Query, ExtractionMethod: method, EvidenceLocator: &locator},
			{FieldPath: "search_model", Value: result.Model, ExtractionMethod: method, EvidenceLocator: &locator},
			{FieldPath: "provider", Value: src.Publisher, ExtractionMethod: method, EvidenceLocator: &locator},
			{FieldPath: "linked_url", Value: h.URL, ExtractionMethod: method, EvidenceLocator: &locator},
		}
		if result.Agent != "" {
			facts = append(facts, domain.EvidenceFact{FieldPath: "search_agent", Value: result.Agent, ExtractionMethod: method, EvidenceLocator: &locator})
		}
		if h.Indexed != "" {
			facts = append(facts, domain.EvidenceFact{FieldPath: "index_observed_date", Value: h.Indexed, ExtractionMethod: method, EvidenceLocator: &locator})
		}
		if h.Publication != "" {
			facts = append(facts, domain.EvidenceFact{FieldPath: "publication_date", Value: h.Publication, ExtractionMethod: method, EvidenceLocator: &locator})
		}
		if h.Deadline != "" {
			facts = append(facts, domain.EvidenceFact{FieldPath: "tender_deadline_dates", Value: h.Deadline, ExtractionMethod: method, EvidenceLocator: &locator})
		}
		if len(h.CPV) > 0 {
			facts = append(facts, domain.EvidenceFact{FieldPath: "cpv", Value: h.CPV, ExtractionMethod: method, EvidenceLocator: &locator})
		}
		if h.Region != "" {
			facts = append(facts, domain.EvidenceFact{FieldPath: "place_of_performance", Value: h.Region, ExtractionMethod: method, EvidenceLocator: &locator})
		}
		ev := &domain.SourceEvidence{SourceID: src.SourceID, CanonicalURL: h.URL, Publisher: h.Publisher, PageTitle: &h.Title, ObservedAt: result.ObservedAt, ContentHash: &digest, RetrievalStatus: "search_index_observed", ExtractorID: &method, Facts: facts}
		if e = s.store.CreateSourceEvidence(ctx, ev); e != nil {
			return n, d, e
		}
		opp := &domain.Opportunity{Title: h.Title, Summary: h.Summary, OpportunityType: typ, Status: domain.OpportunityStatusCandidate, DemandEvidenceType: demand, DemandEvidenceNote: &note, SourceEvidenceIDs: []string{ev.EvidenceID}}
		if h.Region != "" && h.Tender {
			country, community := "ES", "Comunitat Valenciana"
			opp.Geography = &domain.Location{Province: &h.Region, AutonomousCommunity: &community, CountryCode: &country}
		}
		if e = s.store.CreateOpportunity(ctx, opp); e != nil {
			return n, d, e
		}
		if len(created) > 0 && created[0] != nil {
			*created[0] = append(*created[0], opp.OpportunityID)
		}
	}
	return n, d, nil
}
