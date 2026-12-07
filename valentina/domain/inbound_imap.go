package domain

import (
	"context"
	"database/sql"
	"errors"
)

// Cursor exists even if the first poll finds an empty mailbox. Updates are
// committed in the same transaction as the lead ledger.
const inboundIMAPSchema = `
CREATE TABLE IF NOT EXISTS inbound_imap_cursors (
 channel_id TEXT PRIMARY KEY REFERENCES inbound_channels(channel_id),
 uid_validity INTEGER NOT NULL,
 last_uid INTEGER NOT NULL
);
`

type IMAPCursor struct {
	Validity uint32
	LastUID  uint32
}

func (s *Store) GetIMAPCursor(ctx context.Context, id string) (*IMAPCursor, error) {
	var c IMAPCursor
	err := s.db.QueryRowContext(ctx, "SELECT uid_validity,last_uid FROM inbound_imap_cursors WHERE channel_id=?", id).Scan(&c.Validity, &c.LastUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}
