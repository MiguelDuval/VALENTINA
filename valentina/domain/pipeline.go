package domain

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

const pipelineSchema = `
CREATE TABLE IF NOT EXISTS business_pipeline_runs(
 run_id TEXT PRIMARY KEY, status TEXT NOT NULL, started_at TEXT NOT NULL,
 completed_at TEXT NOT NULL DEFAULT '', snapshot TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_pipeline_started ON business_pipeline_runs(started_at DESC,run_id DESC);
`

type PipelineItem struct {
	OpportunityID      string `json:"opportunity_id"`
	Title              string `json:"title"`
	OriginalURL        string `json:"original_url,omitempty"`
	OriginalStatus     string `json:"original_status"`
	OriginalEvidenceID string `json:"original_evidence_id,omitempty"`
	OriginalReason     string `json:"original_reason,omitempty"`
	AuditStatus        string `json:"audit_status"`
	AuditResult        string `json:"audit_result,omitempty"`
	AssessmentStatus   string `json:"assessment_status"`
	AssessmentResult   string `json:"assessment_result,omitempty"`
}
type BusinessPipelineRun struct {
	RunID           string         `json:"run_id"`
	Status          string         `json:"status"`
	StartedAt       time.Time      `json:"started_at"`
	CompletedAt     *time.Time     `json:"completed_at,omitempty"`
	Scout           string         `json:"scout,omitempty"`
	Auditor         string         `json:"auditor"`
	Assessor        string         `json:"assessor"`
	ScoutModel      string         `json:"scout_model,omitempty"`
	AuditorModel    string         `json:"auditor_model"`
	AssessorModel   string         `json:"assessor_model"`
	Services        string         `json:"services"`
	Region          string         `json:"region"`
	SourceIDs       []string       `json:"source_ids"`
	ResearchRunID   string         `json:"research_run_id,omitempty"`
	DiscoveryStatus string         `json:"discovery_status"`
	DiscoveredCount int            `json:"discovered_count"`
	Note            string         `json:"note,omitempty"`
	Items           []PipelineItem `json:"items"`
}

func (s *Store) CreatePipelineRun(ctx context.Context, r *BusinessPipelineRun) error {
	r.RunID = NewRunID()
	r.Status = "running"
	r.StartedAt = time.Now().UTC()
	raw, e := json.Marshal(r)
	if e != nil {
		return e
	}
	_, e = s.db.ExecContext(ctx, `INSERT INTO business_pipeline_runs(run_id,status,started_at,snapshot) VALUES(?,'running',?,?)`, r.RunID, r.StartedAt.Format(time.RFC3339Nano), string(raw))
	return e
}
func (s *Store) UpdatePipelineRun(ctx context.Context, r *BusinessPipelineRun) error {
	raw, e := json.Marshal(r)
	if e != nil {
		return e
	}
	end := ""
	if r.CompletedAt != nil {
		end = r.CompletedAt.UTC().Format(time.RFC3339Nano)
	}
	res, e := s.db.ExecContext(ctx, `UPDATE business_pipeline_runs SET status=?,completed_at=?,snapshot=? WHERE run_id=? AND status='running'`, r.Status, end, string(raw), r.RunID)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return errors.New("pipeline no longer active")
	}
	return nil
}
func (s *Store) ListPipelineRuns(ctx context.Context, limit, offset int) ([]BusinessPipelineRun, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT status,completed_at,snapshot FROM business_pipeline_runs ORDER BY started_at DESC,run_id DESC LIMIT ? OFFSET ?`, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := make([]BusinessPipelineRun, 0)
	for rows.Next() {
		var status, end, raw string
		if e = rows.Scan(&status, &end, &raw); e != nil {
			return nil, e
		}
		var r BusinessPipelineRun
		if e = json.Unmarshal([]byte(raw), &r); e != nil {
			return nil, e
		}
		r.Status = status
		if end != "" {
			v, e := time.Parse(time.RFC3339Nano, end)
			if e != nil {
				return nil, e
			}
			r.CompletedAt = &v
		}
		if status == "interrupted" {
			r.Note = "Interrupted by application shutdown; no automatic retry"
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Store) recoverPipelineRuns(ctx context.Context) error {
	_, e := s.db.ExecContext(ctx, `UPDATE business_pipeline_runs SET status='interrupted',completed_at=? WHERE status='running'`, time.Now().UTC().Format(time.RFC3339Nano))
	return e
}

// Attach one newly retrieved publisher observation without changing the
// candidate's human review status, geography, dates or fit. Transactional.
func (s *Store) AttachPublisherObservation(ctx context.Context, opportunityID string, e *SourceEvidence) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var permitted int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sources WHERE source_id=? AND base_url=? AND approval_status='approved' AND retrieval_method='publisher_page'`, e.SourceID, e.CanonicalURL).Scan(&permitted); err != nil || permitted != 1 {
		return ErrResearchPolicy
	}
	var raw string
	if err = tx.QueryRowContext(ctx, `SELECT source_evidence_ids FROM opportunities WHERE opportunity_id=?`, opportunityID).Scan(&raw); err != nil {
		return err
	}
	var ids []string
	if err = json.Unmarshal([]byte(raw), &ids); err != nil {
		return err
	}
	if len(ids) >= 100 {
		return errors.New("evidence capacity reached")
	}
	e.EvidenceID = NewEvidenceID()
	if e.ObservedAt.IsZero() {
		e.ObservedAt = time.Now().UTC()
	}
	facts, err := json.Marshal(e.Facts)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO source_evidence(evidence_id,source_id,canonical_url,publisher,page_title,observed_at,published_at,content_hash,retrieval_status,extractor_id,extractor_version,facts) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, e.EvidenceID, e.SourceID, e.CanonicalURL, e.Publisher, e.PageTitle, e.ObservedAt.Format(time.RFC3339), timePtr(e.PublishedAt), e.ContentHash, e.RetrievalStatus, e.ExtractorID, e.ExtractorVersion, string(facts))
	if err != nil {
		return err
	}
	ids = append(ids, e.EvidenceID)
	updated, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE opportunities SET source_evidence_ids=? WHERE opportunity_id=?`, string(updated), opportunityID); err != nil {
		return err
	}
	return tx.Commit()
}
