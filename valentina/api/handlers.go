package api

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/scrypster/huginn/internal/valentina/domain"
	"github.com/scrypster/huginn/internal/valentina/sourceadapter"
)

// Server wraps a domain.Store and provides HTTP handlers for VALENTINA API.
type Server struct {
	store                *domain.Store
	log                  *slog.Logger
	fetchSource          func(context.Context, *domain.Source) (*sourceadapter.FetchResult, error)
	searchSource         func(context.Context, *domain.Source, scoutScope) (scoutResult, error)
	businessAgents       businessAgentServices
	businessCreateMu     sync.Mutex
	businessRunMu        sync.Mutex
	inboundPollMu        sync.Mutex
	inboundCredential    func(string) (string, error)
	inboundFetcher       func(context.Context, *domain.InboundChannel, string) ([]normalizedLeadEvent, error)
	nativeInboundFetcher func(context.Context, *domain.InboundChannel, string) (nativePollBatch, error)
	publisherFetcher     func(context.Context, *domain.Source) (string, string, error)
	researchMu           sync.Mutex
	backupMu             sync.Mutex
	activeResearch       map[string]context.CancelFunc
	researchNow          func() time.Time
	allowLegacyIntake    bool
}

// NewServer creates a new VALENTINA API server.
func NewServer(store *domain.Store) *Server {
	if strings.TrimSpace(intakeSecret) == "" {
		if secret := strings.TrimSpace(os.Getenv("VALENTINA_INTAKE_HMAC_SECRET")); secret != "" {
			if err := WithIntakeSecret(secret); err != nil {
				slog.Warn("VALENTINA intake remains disabled: invalid HMAC secret", "reason", err.Error())
			}
		}
	}
	return &Server{
		store:             store,
		activeResearch:    make(map[string]context.CancelFunc),
		researchNow:       time.Now,
		log:               slog.Default(),
		fetchSource:       nil,
		allowLegacyIntake: os.Getenv("VALENTINA_INTAKE_ALLOW_LEGACY_V1") == "1",
	}
}

// maxRequestBody is the maximum allowed request body size (1 MB).
const maxRequestBody = 1 << 20

// withJSON parses a JSON request body into the given target.
// It enforces a body limit and rejects documents with trailing data after the
// first JSON value (e.g. a second JSON object).
func withJSON(r *http.Request, target interface{}) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody+1))
	if err != nil {
		return errors.New("failed to read request body")
	}
	if len(body) > maxRequestBody {
		return errors.New("request body exceeds 1 MB limit")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		if err == io.EOF {
			return errors.New("request body is empty")
		}
		return err
	}
	// Reject a second JSON value after the first.
	// Try decoding another value; if it succeeds (not io.EOF), there's trailing data.
	var extra json.RawMessage
	decodeErr := dec.Decode(&extra)
	if decodeErr != nil && decodeErr != io.EOF {
		return errors.New("request body contains trailing data after JSON object")
	}
	if decodeErr == nil {
		return errors.New("request body contains multiple JSON objects")
	}
	return nil
}

// writeJSON sends a JSON response.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("failed to encode JSON response", "err", err)
	}
}

// writeError sends a JSON error response without leaking SQL details.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeDomainError maps expected domain errors to client responses and hides storage internals.
func writeDomainError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	message := strings.ToLower(err.Error())
	switch {
	case errors.Is(err, sql.ErrNoRows), strings.Contains(message, "not found"):
		writeError(w, http.StatusNotFound, "resource not found")
	case strings.Contains(message, "validation:"), strings.Contains(message, "invalid status transition"), strings.Contains(message, "unsupported entity type"), strings.Contains(message, "required"):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

// intakeSecret is the shared secret for HMAC verification of inbound intake requests.
// It is set via WithIntakeSecret. Empty means the intake endpoint is disabled.
var intakeSecret string

// WithIntakeSecret configures the HMAC secret used to verify inbound intake requests.
// Callers must set this before exposing the intake endpoint. An empty secret disables
// the intake endpoint entirely (fail closed).
func WithIntakeSecret(secret string) error {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		intakeSecret = ""
		return nil
	}
	if len([]byte(secret)) < 32 {
		intakeSecret = ""
		return errors.New("HMAC secret must contain at least 32 bytes")
	}
	intakeSecret = secret
	return nil
}

// intakeRateLimiter is a simple per-IP token bucket for intake rate limiting.
type intakeRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*rateBucket
}

type rateBucket struct {
	tokens float64
	last   time.Time
}

var globalIntakeLimiter = &intakeRateLimiter{
	buckets: make(map[string]*rateBucket),
}

// checkRateLimit returns true if the request is allowed under the rate limit.
// It allows 10 requests per minute per client IP with a burst of 20.
func (rl *intakeRateLimiter) checkRateLimit(clientIP string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	if len(rl.buckets) >= 4096 {
		for ip, bucket := range rl.buckets {
			if now.Sub(bucket.last) > time.Hour {
				delete(rl.buckets, ip)
			}
		}
		if len(rl.buckets) >= 4096 {
			return false
		}
	}
	b, ok := rl.buckets[clientIP]
	if !ok {
		b = &rateBucket{tokens: 20, last: now}
		rl.buckets[clientIP] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.last = now
	b.tokens += elapsed * (10.0 / 60.0) // 10 per minute
	if b.tokens > 20 {
		b.tokens = 20
	}
	if b.tokens < 1.0 {
		return false
	}
	b.tokens--
	return true
}

// Routes returns a map of HTTP method+path to handler for VALENTINA API routes.
func (s *Server) Routes() map[string]http.HandlerFunc {
	routes := map[string]http.HandlerFunc{
		"GET /api/v1/valentina/licenses":                   s.handleLicenses,
		"GET /api/v1/valentina/licenses/third-party":       s.handleThirdPartyLicenses,
		"GET /api/v1/valentina/backup":                     s.handleCRMBackup,
		"GET /api/v1/valentina/opportunities":              s.handleListOpportunities,
		"POST /api/v1/valentina/opportunities":             s.handleCreateOpportunity,
		"GET /api/v1/valentina/opportunities/{id}":         s.handleGetOpportunity,
		"GET /api/v1/valentina/leads":                      s.handleListLeads,
		"POST /api/v1/valentina/leads":                     s.handleCreateLead,
		"GET /api/v1/valentina/leads/{id}":                 s.handleGetLead,
		"GET /api/v1/valentina/companies":                  s.handleListCompanies,
		"POST /api/v1/valentina/companies":                 s.handleCreateCompany,
		"GET /api/v1/valentina/sources":                    s.handleListSources,
		"POST /api/v1/valentina/sources":                   s.handleCreateSource,
		"GET /api/v1/valentina/research-runs":              s.handleListResearchRuns,
		"GET /api/v1/valentina/source-evidence":            s.handleListSourceEvidence,
		"POST /api/v1/valentina/research-runs":             s.handleCreateResearchRun,
		"GET /api/v1/valentina/review-decisions":           s.handleListReviewDecisions,
		"POST /api/v1/valentina/review-decisions":          s.handleCreateReviewDecision,
		"GET /api/v1/valentina/health":                     s.handleHealth,
		"POST /api/v1/valentina/intake":                    s.handleIntakeLead,
		"POST /api/v1/valentina/research-runs/{id}/cancel": s.handleCancelResearchRun,
		"POST /api/v1/valentina/sources/{id}/approve":      s.handleApproveSource,
		"POST /api/v1/valentina/sources/{id}/pause":        s.handlePauseSource,
		"POST /api/v1/valentina/sources/{id}/test":         s.handleTestSource,
		"GET /api/v1/valentina/query-packs":                s.handleListQueryPacks,
		"GET /api/v1/valentina/geography":                  s.handleGetGeography,
		"GET /api/v1/valentina/scout/status":               s.handleScoutStatus,
	}
	for pattern, handler := range s.inboundChannelRoutes() {
		routes[pattern] = handler
	}
	for pattern, handler := range s.pipelineRoutes() {
		routes[pattern] = handler
	}
	for pattern, handler := range s.businessAgentRoutes() {
		routes[pattern] = handler
	}
	for pattern, handler := range s.projectRoutes() {
		routes[pattern] = handler
	}
	return routes
}

// handleHealth returns the health of the VALENTINA domain service.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "valentina-domain"})
}

// handleListOpportunities lists opportunities with optional status filter.
func (s *Server) handleListOpportunities(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit := parseInt(r.URL.Query().Get("limit"), 25)
	if limit < 1 || limit > 100 {
		limit = 25
	}
	offset := parseInt(r.URL.Query().Get("offset"), 0)
	if offset > 100000 {
		offset = 100000
	}
	opps, err := s.store.ListOpportunities(r.Context(), status, limit+1, offset)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	hasMore := len(opps) > limit
	if hasMore {
		opps = opps[:limit]
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"opportunities": opps, "count": len(opps), "has_more": hasMore})
}

// handleCreateOpportunity creates a new opportunity.
func (s *Server) handleCreateOpportunity(w http.ResponseWriter, r *http.Request) {
	var body domain.Opportunity
	if err := withJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.CreateOpportunity(r.Context(), &body); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, body)
}

// handleGetOpportunity returns a single opportunity by ID.
func (s *Server) handleGetOpportunity(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing opportunity id")
		return
	}
	opp, err := s.store.GetOpportunity(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, opp)
}

// handleListLeads lists inbound leads with optional status filter.
func (s *Server) handleListLeads(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit := parseInt(r.URL.Query().Get("limit"), 50)
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := parseInt(r.URL.Query().Get("offset"), 0)
	if offset > 100000 {
		offset = 100000
	}
	channelID := r.URL.Query().Get("channel_id")
	if channelID != "" && !channelIDRE.MatchString(channelID) {
		writeError(w, 400, "invalid channel id")
		return
	}
	leads, err := s.store.ListInboundLeads(r.Context(), status, limit+1, offset, channelID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	hasMore := len(leads) > limit
	if hasMore {
		leads = leads[:limit]
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"leads": leads, "count": len(leads), "has_more": hasMore})
}

// handleCreateLead creates a new inbound lead.
func (s *Server) handleCreateLead(w http.ResponseWriter, r *http.Request) {
	var body domain.InboundLead
	if err := withJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.CompanyID != nil {
		if _, err := s.store.GetCompany(r.Context(), *body.CompanyID); err != nil {
			writeDomainError(w, err)
			return
		}
	}
	if err := s.store.CreateInboundLead(r.Context(), &body); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, body)
}

// handleGetLead returns a single inbound lead by ID.
func (s *Server) handleGetLead(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing lead id")
		return
	}
	lead, err := s.store.GetInboundLead(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

// handleListCompanies lists companies.
func (s *Server) handleListCompanies(w http.ResponseWriter, r *http.Request) {
	companies, err := s.store.ListCompanies(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list companies")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"companies": companies, "count": len(companies)})
}

// handleCreateCompany creates a new company.
func (s *Server) handleCreateCompany(w http.ResponseWriter, r *http.Request) {
	var body domain.Company
	if err := withJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := prepareCompany(&body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.CreateCompany(r.Context(), &body); err != nil {
		if errors.Is(err, domain.ErrCompanyExists) {
			writeError(w, http.StatusConflict, "company already exists")
			return
		}
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, body)
}

// handleListSources lists sources.
func (s *Server) handleListSources(w http.ResponseWriter, r *http.Request) {
	sources, err := s.store.ListSources(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list sources")
		return
	}
	type sourceView struct {
		*domain.Source
		ManualRunAllowed    bool   `json:"manual_run_allowed"`
		ManualRunReason     string `json:"manual_run_reason"`
		VerificationAllowed bool   `json:"verification_allowed"`
	}
	views := make([]sourceView, 0, len(sources))
	for _, src := range sources {
		reason := sourceRunReason(src)
		views = append(views, sourceView{src, reason == "", reason, publisherRunnable(src)})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"sources": views, "count": len(views)})
}

// handleCreateSource creates a new source.
func (s *Server) handleCreateSource(w http.ResponseWriter, r *http.Request) {
	var body domain.Source
	if err := withJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := prepareSourceRegistration(&body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.CreateSource(r.Context(), &body); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, body)
}

// handleListResearchRuns lists research runs.
func (s *Server) handleListResearchRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := s.store.ListResearchRuns(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list research runs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"runs": runs, "count": len(runs)})
}

// handleCreateResearchRun creates a new research run.
// It validates that all requested source IDs exist and are approved.
// If no sources are configured or none are approved, it surfaces a blocked state.
func (s *Server) handleCreateResearchRun(w http.ResponseWriter, r *http.Request) {
	var body struct {
		domain.ResearchRun
		Services  string `json:"services,omitempty"`
		Region    string `json:"region,omitempty"`
		AgentName string `json:"agent_name,omitempty"`
	}
	if err := withJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	scope, err := normalizeScoutScope(body.Services, body.Region)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid research scope")
		return
	}
	seen := make(map[string]bool, len(body.SourceIDs))
	for _, id := range body.SourceIDs {
		if strings.TrimSpace(id) == "" || seen[id] {
			writeError(w, http.StatusBadRequest, "source IDs must be nonempty and unique")
			return
		}
		seen[id] = true
	}

	allSources, err := s.store.ListSources(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if len(allSources) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error":  "no sources configured",
			"detail": "at least one source must be registered before starting a research run",
			"status": "blocked",
		})
		return
	}

	approvedCount := 0
	notApproved := []string{}
	unregistered := []string{}

	if len(body.SourceIDs) == 0 {
		// No specific sources requested - check if any approved source exists
		for _, src := range allSources {
			if sourceRunnable(src) {
				approvedCount++
			}
		}
		if approvedCount == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error":  "no approved sources",
				"detail": "no sources are approved for fetching; approve a source before starting a research run",
				"status": "blocked",
			})
			return
		}
	} else {
		// Validate each requested source ID
		for _, sid := range body.SourceIDs {
			found := false
			for _, src := range allSources {
				if src.SourceID == sid {
					found = true
					if sourceRunnable(src) {
						approvedCount++
					} else {
						notApproved = append(notApproved, sid)
					}
					break
				}
			}
			if !found {
				unregistered = append(unregistered, sid)
			}
		}

		if len(unregistered) > 0 {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error":   "unregistered sources",
				"detail":  "the following source IDs are not registered: " + strings.Join(unregistered, ", "),
				"status":  "blocked",
				"sources": unregistered,
			})
			return
		}
		if len(notApproved) > 0 {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error":   "sources not approved",
				"detail":  "the following sources are not approved for fetching: " + strings.Join(notApproved, ", "),
				"status":  "blocked",
				"sources": notApproved,
			})
			return
		}
		if approvedCount == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error":  "no approved sources",
				"detail": "none of the requested sources are approved for fetching",
				"status": "blocked",
			})
			return
		}
	}

	// All source approvals were checked above. Resolve the exact approved
	// records and enforce the manual fetch budget before writing a run.
	selected := make([]*domain.Source, 0, len(allSources))
	if len(body.SourceIDs) == 0 {
		for _, src := range allSources {
			if sourceRunnable(src) {
				selected = append(selected, src)
			}
		}
	} else {
		for _, sid := range body.SourceIDs {
			for _, src := range allSources {
				if sid == src.SourceID {
					selected = append(selected, src)
					break
				}
			}
		}
	}
	if body.AgentName != "" {
		execution, agentErr := s.resolveBusinessAgent(body.AgentName, "scout")
		if agentErr != nil {
			writeError(w, http.StatusBadRequest, "search agent unavailable")
			return
		}
		hasAI := false
		for _, src := range selected {
			if usesAIPlanner(src.RetrievalMethod) {
				hasAI = true
			}
		}
		if !hasAI {
			writeError(w, http.StatusBadRequest, "search agent requires an AI search index")
			return
		}
		scope.Agent = execution
	}
	run, err := s.performResearch(r.Context(), selected, scope)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrResearchBusy):
			writeError(w, 409, "research source busy")
		case errors.Is(err, domain.ErrResearchQuota):
			writeError(w, 429, "research quota unavailable")
		case errors.Is(err, domain.ErrResearchPolicy):
			writeError(w, 400, "research policy invalid")
		default:
			writeError(w, 503, "research admission or finalization unavailable")
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{"run": run})
}

func (s *Server) performResearch(ctx context.Context, selected []*domain.Source, scope scoutScope) (*domain.ResearchRun, error) {
	ids := make([]string, 0, len(selected))
	for _, src := range selected {
		ids = append(ids, src.SourceID)
	}
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	s.researchMu.Lock()
	run, err := s.store.AdmitResearchRun(runCtx, ids, s.researchNow())
	if err == nil {
		s.activeResearch[run.RunID] = stop
	}
	s.researchMu.Unlock()
	if err != nil {
		return nil, err
	}
	note, runErr := s.executeManualResearch(runCtx, run, selected, scope)
	s.researchMu.Lock()
	defer s.researchMu.Unlock()
	defer delete(s.activeResearch, run.RunID)
	status := "completed"
	if runErr != nil {
		status = "failed"
	}
	if runCtx.Err() != nil {
		status = "failed"
		note += "; research interrupted or cancelled; manual retry required"
	}
	persistCtx, cancelPersist := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelPersist()
	if err = s.store.UpdateResearchRun(persistCtx, run.RunID, status, run.CandidateCount, run.VerifiedCount, run.DuplicateCount, run.AcceptedCount, run.RejectedCount, note); err != nil {
		return run, err
	}
	return s.store.GetResearchRun(persistCtx, run.RunID)
}

// handleListSourceEvidence returns only evidence records referenced by the supplied IDs.
func (s *Server) handleListSourceEvidence(w http.ResponseWriter, r *http.Request) {
	ids := r.URL.Query()["id"]
	if len(ids) > 100 {
		writeError(w, http.StatusBadRequest, "at most 100 evidence IDs may be requested")
		return
	}
	for i, id := range ids {
		ids[i] = strings.TrimSpace(id)
		if ids[i] == "" {
			writeError(w, http.StatusBadRequest, "evidence IDs must not be empty")
			return
		}
	}
	evidence, err := s.store.ListSourceEvidenceByIDs(r.Context(), ids)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"evidence": evidence, "count": len(evidence)})
}

// handleListReviewDecisions lists decisions for exactly one entity.
func (s *Server) handleListReviewDecisions(w http.ResponseWriter, r *http.Request) {
	entityType := strings.TrimSpace(r.URL.Query().Get("entity_type"))
	entityID := strings.TrimSpace(r.URL.Query().Get("entity_id"))
	if entityType == "" || entityID == "" {
		writeError(w, http.StatusBadRequest, "entity_type and entity_id are required")
		return
	}
	if entityType != "opportunity" && entityType != "inbound_lead" {
		writeError(w, http.StatusBadRequest, "unsupported entity_type")
		return
	}
	decisions, err := s.store.ListReviewDecisionsForEntity(r.Context(), entityType, entityID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"decisions": decisions, "count": len(decisions)})
}

// handleCreateReviewDecision creates a new review decision.
func (s *Server) handleCreateReviewDecision(w http.ResponseWriter, r *http.Request) {
	var body domain.ReviewDecision
	if err := withJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.CreateReviewDecision(r.Context(), &body); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, body)
}

// parseInt parses an integer query parameter with a default value.
func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 0 {
		return def
	}
	return v
}

// intakeRequest is the validated payload for the secure inbound intake endpoint.
type intakeRequest struct {
	ChannelID            string   `json:"channel_id,omitempty"`
	RequestSummary       string   `json:"request_summary"`
	InboundChannel       string   `json:"inbound_channel"`
	RequestedServices    []string `json:"requested_services,omitempty"`
	Municipality         *string  `json:"municipality,omitempty"`
	Province             *string  `json:"province,omitempty"`
	AutonomousCommunity  *string  `json:"autonomous_community,omitempty"`
	CountryCode          *string  `json:"country_code,omitempty"`
	LocationText         *string  `json:"location_text,omitempty"`
	Budget               *float64 `json:"budget,omitempty"`
	BudgetCurrency       *string  `json:"budget_currency,omitempty"`
	DesiredTiming        *string  `json:"desired_timing,omitempty"`
	CompanyID            *string  `json:"company_id,omitempty"`
	ContactName          *string  `json:"contact_name,omitempty"`
	ContactEmail         *string  `json:"contact_email,omitempty"`
	ContactPhone         *string  `json:"contact_phone,omitempty"`
	ContactPurpose       *string  `json:"contact_purpose,omitempty"`
	PrivacyNotice        bool     `json:"privacy_notice"`
	PrivacyNoticeVersion *string  `json:"privacy_notice_version,omitempty"`
	Consent              bool     `json:"consent"`
	IdempotencyKey       string   `json:"idempotency_key,omitempty"`
	Website              string   `json:"website,omitempty"`
}

type intakeResponse struct {
	LeadID    string `json:"lead_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Duplicate bool   `json:"duplicate,omitempty"`
}

// verifyIntakeHMAC checks the HMAC-SHA256 signature on inbound intake requests.
func (s *Server) verifyIntakeHMAC(r *http.Request, body []byte) bool {
	if strings.TrimSpace(intakeSecret) == "" {
		return false
	}
	signatures := r.Header.Values("X-Valentina-Signature")
	versions := r.Header.Values("X-Valentina-Signature-Version")
	timestamps := r.Header.Values("X-Valentina-Timestamp")
	if len(signatures) != 1 || len(signatures[0]) != 64 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(intakeSecret))
	if len(versions) == 1 && versions[0] == "v2" {
		if len(timestamps) != 1 {
			return false
		}
		stamp := timestamps[0]
		seconds, err := strconv.ParseInt(stamp, 10, 64)
		// Canonical positive decimal Unix seconds only: no signs, spaces,
		// fractions, duplicate/comma-joined headers or alternate encodings.
		if err != nil || seconds <= 0 || strconv.FormatInt(seconds, 10) != stamp {
			return false
		}
		now := time.Now().Unix()
		if seconds < now-300 || seconds > now+300 {
			return false
		}
		mac.Write([]byte("v2\n" + stamp + "\n"))
	} else if !s.allowLegacyIntake || len(timestamps) != 0 ||
		!(len(versions) == 0 || (len(versions) == 1 && versions[0] == "v1")) {
		// Never downgrade a malformed v2 request, even during migration.
		return false
	}
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signatures[0]), []byte(expected))
}

// handleIntakeLead is the secure inbound lead intake endpoint.
func (s *Server) handleIntakeLead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if strings.TrimSpace(intakeSecret) == "" {
		writeError(w, http.StatusServiceUnavailable, "intake endpoint is disabled: HMAC secret is not configured")
		return
	}
	clientIP := strings.TrimSpace(r.RemoteAddr)
	if host, _, splitErr := net.SplitHostPort(clientIP); splitErr == nil {
		clientIP = host
	}
	if clientIP == "" {
		clientIP = "unknown"
	}
	if !globalIntakeLimiter.checkRateLimit(clientIP) {
		w.Header().Set("Retry-After", "6")
		writeError(w, http.StatusTooManyRequests, "intake rate limit exceeded")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read request body")
		return
	}
	if len(body) > maxRequestBody {
		writeError(w, http.StatusBadRequest, "request body exceeds 1 MB limit")
		return
	}
	if !s.verifyIntakeHMAC(r, body) {
		writeError(w, http.StatusUnauthorized, "invalid or missing signature")
		return
	}
	var req intakeRequest
	if err := withJSONFromBytes(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid intake JSON")
		return
	}
	if strings.TrimSpace(req.Website) != "" {
		slog.Warn("intake honeypot triggered; treating as spam")
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.RequestSummary == "" {
		writeError(w, http.StatusBadRequest, "request_summary is required")
		return
	}
	if req.InboundChannel == "" {
		writeError(w, http.StatusBadRequest, "inbound_channel is required")
		return
	}
	if !req.Consent {
		writeError(w, http.StatusBadRequest, "consent is required")
		return
	}
	if !req.PrivacyNotice {
		writeError(w, http.StatusBadRequest, "privacy notice must be acknowledged")
		return
	}
	if req.PrivacyNoticeVersion != nil {
		version := strings.TrimSpace(*req.PrivacyNoticeVersion)
		if len(version) == 0 || len(version) > 128 {
			writeError(w, http.StatusBadRequest, "privacy_notice_version must be 1-128 characters")
			return
		}
		req.PrivacyNoticeVersion = &version
	}
	if strings.TrimSpace(req.IdempotencyKey) == "" {
		writeError(w, http.StatusBadRequest, "idempotency_key is required")
		return
	}
	if len(strings.TrimSpace(req.IdempotencyKey)) < 8 || len(strings.TrimSpace(req.IdempotencyKey)) > 200 {
		writeError(w, http.StatusBadRequest, "idempotency_key must be between 8 and 200 characters")
		return
	}
	lead := &domain.InboundLead{
		RequestSummary:       req.RequestSummary,
		InboundChannel:       req.InboundChannel,
		RequestedServices:    req.RequestedServices,
		PrivacyNoticeVersion: req.PrivacyNoticeVersion,
		ConsentAt:            func() *time.Time { t := time.Now().UTC(); return &t }(),
	}
	if req.PrivacyNotice {
		lead.PrivacyNotice = &req.PrivacyNotice
	}
	if req.Municipality != nil || req.Province != nil || req.AutonomousCommunity != nil || req.CountryCode != nil || req.LocationText != nil {
		lead.ProjectLocation = &domain.Location{
			Municipality:        req.Municipality,
			Province:            req.Province,
			AutonomousCommunity: req.AutonomousCommunity,
			CountryCode:         req.CountryCode,
			LocationText:        req.LocationText,
		}
	}
	if req.Budget != nil || req.BudgetCurrency != nil || req.DesiredTiming != nil {
		lead.Budget = req.Budget
		lead.BudgetCurrency = req.BudgetCurrency
		lead.DesiredTiming = req.DesiredTiming
	}
	if req.CompanyID != nil {
		lead.CompanyID = req.CompanyID
	}
	if req.ContactName != nil || req.ContactEmail != nil || req.ContactPhone != nil || req.ContactPurpose != nil {
		lead.ContactInfo = &domain.ContactInfo{
			Name:    req.ContactName,
			Email:   req.ContactEmail,
			Phone:   req.ContactPhone,
			Purpose: req.ContactPurpose,
		}
	}
	// The original HMAC-authenticated bytes are the idempotency identity.
	// This persists only a digest, not a second copy of the contact payload.
	digest := sha256.Sum256(body)
	var duplicate bool
	var leadID string
	if req.ChannelID != "" {
		if r.Header.Get("X-Valentina-Signature-Version") != "v2" {
			writeError(w, http.StatusUnauthorized, "registered channels require v2 signature")
			return
		}
		results, e := s.store.ImportChannelLeads(r.Context(), req.ChannelID, "signed_push", req.InboundChannel, []domain.ChannelLeadEvent{{ExternalID: strings.TrimSpace(req.IdempotencyKey), Digest: hex.EncodeToString(digest[:]), Lead: lead}})
		err = e
		if e == nil {
			duplicate = results[0].Duplicate
			leadID = results[0].LeadID
		}
		if errors.Is(e, domain.ErrChannelUnavailable) {
			writeError(w, http.StatusConflict, "inbound channel unavailable")
			return
		}
	} else {
		duplicate, leadID, err = s.store.CreateInboundLeadIdempotent(r.Context(), lead, req.IdempotencyKey, hex.EncodeToString(digest[:]))
	}
	if errors.Is(err, domain.ErrIdempotencyConflict) {
		writeError(w, http.StatusConflict, "idempotency key was already used for a different payload")
		return
	}
	if err != nil {
		// Do not reflect contact data, schema values or database errors.
		if strings.Contains(err.Error(), "validation:") {
			writeError(w, http.StatusBadRequest, "invalid intake fields")
		} else {
			writeError(w, http.StatusInternalServerError, "intake could not be persisted")
		}
		return
	}
	if duplicate {
		writeJSON(w, http.StatusOK, intakeResponse{
			LeadID: leadID, Status: "duplicate", Message: "request was already received", Duplicate: true,
		})
		return
	}
	writeJSON(w, http.StatusCreated, intakeResponse{
		LeadID: lead.LeadID, Status: string(lead.Status), Message: "intake received",
	})
}

// withJSONFromBytes parses JSON from a byte slice into the given target.
func withJSONFromBytes(data []byte, target interface{}) error {
	if len(data) == 0 {
		return errors.New("request body is empty")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		if err == io.EOF {
			return errors.New("request body is empty")
		}
		return err
	}
	var extra json.RawMessage
	decodeErr := dec.Decode(&extra)
	if decodeErr != nil && decodeErr != io.EOF {
		return errors.New("request body contains trailing data after JSON object")
	}
	if decodeErr == nil {
		return errors.New("request body contains multiple JSON objects")
	}
	return nil
}
