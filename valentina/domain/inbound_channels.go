package domain

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const inboundChannelSchema = `
CREATE TABLE IF NOT EXISTS inbound_channels (
 channel_id TEXT PRIMARY KEY, name TEXT NOT NULL, kind TEXT NOT NULL,
 account TEXT NOT NULL, mode TEXT NOT NULL, endpoint TEXT NOT NULL DEFAULT '',
 enabled INTEGER NOT NULL DEFAULT 0, reviewed_at TEXT NOT NULL,
 last_poll_attempt TEXT NOT NULL DEFAULT '', last_poll_status TEXT NOT NULL DEFAULT '',
 poll_day TEXT NOT NULL DEFAULT '', poll_count INTEGER NOT NULL DEFAULT 0,
 UNIQUE(kind,account)
);
CREATE TABLE IF NOT EXISTS inbound_channel_events (
 channel_id TEXT NOT NULL REFERENCES inbound_channels(channel_id),
 external_id TEXT NOT NULL, payload_sha256 TEXT NOT NULL,
 lead_id TEXT NOT NULL REFERENCES inbound_leads(lead_id), received_at TEXT NOT NULL,
 PRIMARY KEY(channel_id,external_id)
);
CREATE INDEX IF NOT EXISTS idx_channel_events_lead ON inbound_channel_events(lead_id);
`

var ErrChannelUnavailable = errors.New("inbound channel unavailable")
var ErrChannelDuplicate = errors.New("inbound channel already exists")
var ErrChannelPollQuota = errors.New("inbound channel poll quota unavailable")

type InboundChannel struct {
	ID              string `json:"channel_id"`
	Name            string `json:"name"`
	Kind            string `json:"kind"`
	Account         string `json:"account"`
	Mode            string `json:"mode"`
	Endpoint        string `json:"endpoint,omitempty"`
	Enabled         bool   `json:"enabled"`
	ReviewedAt      string `json:"reviewed_at"`
	LastPollAttempt string `json:"last_poll_attempt,omitempty"`
	LastPollStatus  string `json:"last_poll_status,omitempty"`
	ReceivedCount   int    `json:"received_count"`
	LastReceivedAt  string `json:"last_received_at,omitempty"`
}

const channelSelect = `SELECT c.channel_id,c.name,c.kind,c.account,c.mode,c.endpoint,c.enabled,c.reviewed_at,c.last_poll_attempt,c.last_poll_status,COUNT(e.lead_id),COALESCE(MAX(e.received_at),'') FROM inbound_channels c LEFT JOIN inbound_channel_events e ON c.channel_id=e.channel_id`

type rowScanner interface{ Scan(...any) error }

func scanChannel(row rowScanner) (*InboundChannel, error) {
	var c InboundChannel
	e := row.Scan(&c.ID, &c.Name, &c.Kind, &c.Account, &c.Mode, &c.Endpoint, &c.Enabled, &c.ReviewedAt, &c.LastPollAttempt, &c.LastPollStatus, &c.ReceivedCount, &c.LastReceivedAt)
	return &c, e
}
func (s *Store) ListInboundChannels(ctx context.Context) ([]*InboundChannel, error) {
	rows, e := s.db.QueryContext(ctx, channelSelect+" GROUP BY c.channel_id ORDER BY c.kind,c.name,c.channel_id")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := make([]*InboundChannel, 0)
	for rows.Next() {
		c, e := scanChannel(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (s *Store) GetInboundChannel(ctx context.Context, id string) (*InboundChannel, error) {
	return scanChannel(s.db.QueryRowContext(ctx, channelSelect+" WHERE c.channel_id=? GROUP BY c.channel_id", id))
}
func (s *Store) CreateInboundChannel(ctx context.Context, c *InboundChannel) error {
	c.ID = NewCompanyID()
	c.ReviewedAt = time.Now().UTC().Format(time.RFC3339)
	res, e := s.db.ExecContext(ctx, `INSERT INTO inbound_channels(channel_id,name,kind,account,mode,endpoint,enabled,reviewed_at) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(kind,account) DO NOTHING`, c.ID, c.Name, c.Kind, c.Account, c.Mode, c.Endpoint, c.Enabled, c.ReviewedAt)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return ErrChannelDuplicate
	}
	return nil
}
func (s *Store) SetInboundChannel(ctx context.Context, id, name string, enabled bool) error {
	res, e := s.db.ExecContext(ctx, `UPDATE inbound_channels SET name=CASE WHEN ?='' THEN name ELSE ? END, enabled=? WHERE channel_id=?`, name, name, enabled, id)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return ErrChannelUnavailable
	}
	return nil
}

type ChannelLeadEvent struct {
	ExternalID, Digest string
	Lead               *InboundLead
}
type ChannelLeadResult struct {
	ExternalID string `json:"external_id"`
	LeadID     string `json:"lead_id"`
	Duplicate  bool   `json:"duplicate"`
}

// One transaction covers all events, channel admission, exact idempotency and
// lead insertion. No partial success or secondary copy of contact payloads.
// Paused channels cannot be ingested even if a network response is in flight.
func (s *Store) ImportChannelLeads(ctx context.Context, id, mode, expectedKind string, events []ChannelLeadEvent) ([]ChannelLeadResult, error) {
	return s.ImportChannelLeadsWithCursor(ctx, id, mode, expectedKind, events, nil)
}

func (s *Store) ImportChannelLeadsWithCursor(ctx context.Context, id, mode, expectedKind string, events []ChannelLeadEvent, cursor *IMAPCursor) ([]ChannelLeadResult, error) {
	if len(events) > 100 || (mode == "imap_poll") != (cursor != nil) || (cursor != nil && cursor.Validity == 0) {
		return nil, ErrChannelUnavailable
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var kind, name, actualMode string
	var enabled bool
	if e = tx.QueryRowContext(ctx, `SELECT kind,name,mode,enabled FROM inbound_channels WHERE channel_id=?`, id).Scan(&kind, &name, &actualMode, &enabled); e != nil {
		return nil, ErrChannelUnavailable
	}
	if !enabled || actualMode != mode || (expectedKind != "" && kind != expectedKind) {
		return nil, ErrChannelUnavailable
	}
	out := make([]ChannelLeadResult, 0, len(events))
	for _, event := range events {
		if event.Lead == nil || strings.TrimSpace(event.ExternalID) == "" || len(event.ExternalID) > 200 || len(event.Digest) != 64 {
			return nil, ErrChannelUnavailable
		}
		var leadID, digest string
		e = tx.QueryRowContext(ctx, `SELECT lead_id,payload_sha256 FROM inbound_channel_events WHERE channel_id=? AND external_id=?`, id, event.ExternalID).Scan(&leadID, &digest)
		if e == nil {
			if digest != event.Digest {
				return nil, ErrIdempotencyConflict
			}
			out = append(out, ChannelLeadResult{event.ExternalID, leadID, true})
			continue
		}
		if !errors.Is(e, sql.ErrNoRows) {
			return nil, e
		}
		lead := event.Lead
		lead.LeadID = ""
		lead.Status = InboundLeadStatusNew
		lead.InboundChannel = kind + " · " + name
		ref := id + ":" + event.ExternalID
		lead.ChannelMessageRef = &ref
		if e = createInboundLead(ctx, tx, lead); e != nil {
			return nil, e
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO inbound_channel_events(channel_id,external_id,payload_sha256,lead_id,received_at) VALUES(?,?,?,?,?)`, id, event.ExternalID, event.Digest, lead.LeadID, time.Now().UTC().Format(time.RFC3339Nano)); e != nil {
			return nil, e
		}
		out = append(out, ChannelLeadResult{event.ExternalID, lead.LeadID, false})
	}
	if cursor != nil {
		var previous IMAPCursor
		err := tx.QueryRowContext(ctx, "SELECT uid_validity,last_uid FROM inbound_imap_cursors WHERE channel_id=?", id).Scan(&previous.Validity, &previous.LastUID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if err == nil && previous.Validity == cursor.Validity && previous.LastUID > cursor.LastUID {
			return nil, ErrChannelUnavailable
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO inbound_imap_cursors(channel_id,uid_validity,last_uid) VALUES(?,?,?) ON CONFLICT(channel_id) DO UPDATE SET uid_validity=excluded.uid_validity,last_uid=excluded.last_uid", id, cursor.Validity, cursor.LastUID); e != nil {
			return nil, e
		}
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return out, nil
}
func (s *Store) ReserveChannelPoll(ctx context.Context, id string, now time.Time) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var mode, last, status, day string
	var enabled bool
	var count int
	if e = tx.QueryRowContext(ctx, `SELECT mode,enabled,last_poll_attempt,last_poll_status,poll_day,poll_count FROM inbound_channels WHERE channel_id=?`, id).Scan(&mode, &enabled, &last, &status, &day, &count); e != nil {
		return ErrChannelUnavailable
	}
	if !enabled || (mode != "json_poll" && mode != "imap_poll" && mode != "telegram_bot") {
		return ErrChannelUnavailable
	}
	now = now.UTC()
	today := now.Format("2006-01-02")
	if day != today {
		count = 0
	}
	if status == "running" || count >= 48 || (!parseTime(last).IsZero() && now.Sub(parseTime(last)) < time.Minute) {
		return ErrChannelPollQuota
	}
	if _, e = tx.ExecContext(ctx, `UPDATE inbound_channels SET last_poll_attempt=?,last_poll_status='running',poll_day=?,poll_count=? WHERE channel_id=?`, now.Format(time.RFC3339Nano), today, count+1, id); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) FinishChannelPoll(ctx context.Context, id, status string) error {
	if status != "completed" && status != "failed" {
		return ErrChannelUnavailable
	}
	_, e := s.db.ExecContext(ctx, `UPDATE inbound_channels SET last_poll_status=? WHERE channel_id=? AND last_poll_status='running'`, status, id)
	return e
}
func (s *Store) recoverChannelPolls(ctx context.Context) error {
	_, e := s.db.ExecContext(ctx, `UPDATE inbound_channels SET last_poll_status='interrupted' WHERE last_poll_status='running'`)
	return e
}
