package domain

import (
	"context"
	"time"
)

// Agent definitions belong to the native agent store. This table records only
// completed manual, read-only CRM task outcomes, not a second agent registry.
// Research runs retain their existing separate admission and recovery contract.
const businessAgentRunSchema = `CREATE TABLE IF NOT EXISTS business_agent_runs (
 run_id TEXT PRIMARY KEY,
 agent_name TEXT NOT NULL,
 role TEXT NOT NULL,
 model TEXT NOT NULL,
 opportunity_id TEXT NOT NULL DEFAULT '',
 task TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('completed','failed','cancelled')),
 result TEXT NOT NULL DEFAULT '',
 started_at TEXT NOT NULL,
 completed_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_business_agent_runs_completed ON business_agent_runs(completed_at DESC, run_id DESC);
`

type BusinessAgentRun struct {
	RunID         string    `json:"run_id"`
	AgentName     string    `json:"agent_name"`
	Role          string    `json:"role"`
	Model         string    `json:"model"`
	OpportunityID string    `json:"opportunity_id,omitempty"`
	Task          string    `json:"task"`
	Status        string    `json:"status"`
	Result        string    `json:"result"`
	StartedAt     time.Time `json:"started_at"`
	CompletedAt   time.Time `json:"completed_at"`
}

func (s *Store) SaveBusinessAgentRun(ctx context.Context, r *BusinessAgentRun) error {
	if r.RunID == "" {
		r.RunID = NewRunID()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO business_agent_runs(run_id,agent_name,role,model,opportunity_id,task,status,result,started_at,completed_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		r.RunID, r.AgentName, r.Role, r.Model, r.OpportunityID, r.Task, r.Status, r.Result, r.StartedAt.UTC().Format(time.RFC3339Nano), r.CompletedAt.UTC().Format(time.RFC3339Nano))
	return err
}
func (s *Store) ListBusinessAgentRuns(ctx context.Context, limit, offset int, opportunityID string) ([]*BusinessAgentRun, error) {
	query := `SELECT run_id,agent_name,role,model,opportunity_id,task,status,result,started_at,completed_at FROM business_agent_runs`
	args := []any{}
	if opportunityID != "" {
		query += " WHERE opportunity_id = ?"
		args = append(args, opportunityID)
	}
	query += " ORDER BY completed_at DESC, run_id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := make([]*BusinessAgentRun, 0)
	for rows.Next() {
		var r BusinessAgentRun
		var start, end string
		if e := rows.Scan(&r.RunID, &r.AgentName, &r.Role, &r.Model, &r.OpportunityID, &r.Task, &r.Status, &r.Result, &start, &end); e != nil {
			return nil, e
		}
		if r.StartedAt, err = time.Parse(time.RFC3339Nano, start); err != nil {
			return nil, err
		}
		if r.CompletedAt, err = time.Parse(time.RFC3339Nano, end); err != nil {
			return nil, err
		}
		runs = append(runs, &r)
	}
	return runs, rows.Err()
}
