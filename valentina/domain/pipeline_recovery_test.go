package domain

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPipelineAndChannelRecovery(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "synthetic.sqlite")
	s, e := NewStore(ctx, file)
	if e != nil {
		t.Fatal(e)
	}
	c := &InboundChannel{Name: "Fixture", Kind: "email", Account: "fixture", Mode: "json_poll", Endpoint: "https://example.test/api/events", Enabled: true}
	if e = s.CreateInboundChannel(ctx, c); e != nil {
		t.Fatal(e)
	}
	if e = s.ReserveChannelPoll(ctx, c.ID, time.Now()); e != nil {
		t.Fatal(e)
	}
	ev := ChannelLeadEvent{ExternalID: "fixture-1", Digest: strings.Repeat("a", 64), Lead: &InboundLead{RequestSummary: "Fixture lead"}}
	rows, e := s.ImportChannelLeads(ctx, c.ID, "json_poll", "", []ChannelLeadEvent{ev})
	if e != nil || len(rows) != 1 {
		t.Fatal(e)
	}
	r := &BusinessPipelineRun{DiscoveryStatus: "running", Items: []PipelineItem{}}
	if e = s.CreatePipelineRun(ctx, r); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = NewStore(ctx, file)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	hist, e := s.ListPipelineRuns(ctx, 10, 0)
	if e != nil || len(hist) != 1 || hist[0].Status != "interrupted" {
		t.Fatal("pipeline recovery failed", e)
	}
	got, e := s.GetInboundChannel(ctx, c.ID)
	if e != nil || got.LastPollStatus != "interrupted" || got.ReceivedCount != 1 {
		t.Fatal("channel recovery failed", e)
	}
	if e = s.ReserveChannelPoll(ctx, c.ID, time.Now()); e != ErrChannelPollQuota {
		t.Fatal("restart reset quota", e)
	}
	replay, e := s.ImportChannelLeads(ctx, c.ID, "json_poll", "", []ChannelLeadEvent{ev})
	if e != nil || len(replay) != 1 || !replay[0].Duplicate || replay[0].LeadID != rows[0].LeadID {
		t.Fatal("restart lost event ledger", e)
	}
}
