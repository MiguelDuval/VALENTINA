package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/scrypster/huginn/internal/valentina/domain"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTelegramProviderNormalizationAndAcknowledgment(t *testing.T) {
	c := &domain.InboundChannel{Account: "@fixture_orders_bot", Mode: "telegram_bot"}
	const token = "12345:synthetic_fixture_token_only"
	calls := 0
	now := time.Now().Unix()
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "api.telegram.org" || r.URL.Scheme != "https" || r.Method != "POST" || !strings.HasPrefix(r.URL.Path, "/bot"+token+"/") {
			t.Fatal("unscoped Telegram request")
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		var body string
		switch calls {
		case 1:
			if !strings.HasSuffix(r.URL.Path, "/getMe") {
				t.Fatal("identity verification omitted")
			}
			body = `{"ok":true,"result":{"is_bot":true,"username":"fixture_orders_bot"}}`
		case 2:
			if !strings.HasSuffix(r.URL.Path, "/getUpdates") || r.Form.Get("offset") != "" || r.Form.Get("limit") != "30" {
				t.Fatal("initial poll must not acknowledge")
			}
			body = fmt.Sprintf(`{"ok":true,"result":[
    {"update_id":10,"message":{"message_id":51,"date":%d,"text":"Repair request","chat":{"id":100,"type":"private"},"from":{"first_name":"Synthetic"}}},
    {"update_id":11,"message":{"message_id":52,"date":%d,"caption":"Caption request","chat":{"id":100,"type":"private"},"from":{"username":"fixture"}}},
    {"update_id":12,"message":{"message_id":53,"date":%d,"text":"Group","chat":{"id":-100,"type":"group"},"from":{"first_name":"Other"}}},
    {"update_id":13,"message":{"message_id":54,"date":%d,"text":"/start","chat":{"id":100,"type":"private"},"from":{"first_name":"Synthetic"}}}
   ]}`, now, now, now, now)
		case 3:
			if r.Form.Get("offset") != "14" || r.Form.Get("limit") != "1" {
				t.Fatal("incorrect post-commit acknowledgment")
			}
			body = `{"ok":true,"result":[]}`
		default:
			t.Fatal("unexpected request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	batch, err := telegramBatch(context.Background(), client, c, token)
	if err != nil || calls != 2 || len(batch.events) != 2 || batch.skipped != 2 || batch.acknowledge == nil {
		t.Fatalf("bad normalized batch: %v calls=%d", err, calls)
	}
	if batch.events[0].ExternalID != "tg:100:51" || batch.events[0].OriginalContent != "Repair request" || batch.events[1].ContactName != "@fixture" || batch.events[0].ConsentAt != nil {
		t.Fatal("wrong Telegram event")
	}
	if err = batch.acknowledge(context.Background()); err != nil || calls != 3 {
		t.Fatal("acknowledgment failed", err)
	}
	c.Account = "@wrong_bot"
	calls = 0
	if _, err = telegramBatch(context.Background(), client, c, token); err == nil || calls != 1 {
		t.Fatal("wrong bot identity accepted")
	}
}

func TestNativeChannelAdmissionAndCommitBeforeAck(t *testing.T) {
	s := testServer(t)
	defer s.store.Close()
	for _, body := range []channelCreate{
		{Name: "Fixture", Kind: "email", Account: "fixture@example.test", Mode: "telegram_bot", Confirm: true},
		{Name: "Fixture", Kind: "telegram", Account: "fixture_bot", Mode: "telegram_bot", Endpoint: "https://example.test/a", Confirm: true},
		{Name: "Fixture", Kind: "email", Account: "fixture@example.test", Mode: "imap_poll", Endpoint: "127.0.0.1", Confirm: true},
		{Name: "Fixture", Kind: "email", Account: "fixture@example.test", Mode: "imap_poll", Endpoint: "imap.example.test:143", Confirm: true},
		{Name: "Fixture", Kind: "email", Account: "not an email", Mode: "imap_poll", Endpoint: "imap.example.test", Confirm: true},
		{Name: "Fixture", Kind: "instagram", Account: "fixture@example.test", Mode: "imap_poll", Endpoint: "imap.example.test", Confirm: true},
	} {
		if w := businessPost(t, s.handleCreateChannel, body); w.Code != 400 {
			t.Fatal("invalid native mode accepted", w.Code)
		}
	}
	c := fixtureChannel(t, s, "telegram", "@fixture_orders_bot", "telegram_bot", "")
	s.inboundCredential = func(string) (string, error) { return "12345:synthetic_fixture_token_only", nil }
	enableChannel(t, s, c)
	ack := false
	s.nativeInboundFetcher = func(ctx context.Context, got *domain.InboundChannel, token string) (nativePollBatch, error) {
		return nativePollBatch{events: []normalizedLeadEvent{{ExternalID: "tg:100:51", RequestSummary: "Synthetic order"}},
			acknowledge: func(ctx context.Context) error {
				actual, e := s.store.GetInboundChannel(ctx, got.ID)
				if e != nil || actual.ReceivedCount != 1 {
					t.Fatal("ack ran before commit")
				}
				ack = true
				return nil
			}}, nil
	}
	w := channelPost(t, s.handleChannelPoll, c.ID, map[string]any{"confirm": true})
	if w.Code != 200 || !ack || strings.Contains(w.Body.String(), "synthetic_fixture_token_only") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = channelPost(t, s.handleChannelPoll, c.ID, map[string]any{"confirm": true}); w.Code != 429 {
		t.Fatal("native poll quota not enforced")
	}
	paused := fixtureChannel(t, s, "telegram", "@fixture_paused_bot", "telegram_bot", "")
	enableChannel(t, s, paused)
	ack = false
	s.nativeInboundFetcher = func(ctx context.Context, got *domain.InboundChannel, token string) (nativePollBatch, error) {
		if e := s.store.SetInboundChannel(ctx, got.ID, "", false); e != nil {
			t.Fatal(e)
		}
		return nativePollBatch{events: []normalizedLeadEvent{{ExternalID: "tg:100:52", RequestSummary: "Should not import"}},
			acknowledge: func(context.Context) error { ack = true; return nil }}, nil
	}
	if w = channelPost(t, s.handleChannelPoll, paused.ID, map[string]any{"confirm": true}); w.Code != 409 || ack {
		t.Fatal("paused in-flight native poll acknowledged", w.Code)
	}
}

func TestIMAPCursorAndLeadsCommitAtomically(t *testing.T) {
	ctx := context.Background()
	s := testServer(t)
	defer s.store.Close()
	c := fixtureChannel(t, s, "email", "fixture@example.test", "imap_poll", "imap.example.test")
	s.inboundCredential = func(string) (string, error) { return "synthetic-app-password", nil }
	enableChannel(t, s, c)
	s.nativeInboundFetcher = func(ctx context.Context, got *domain.InboundChannel, token string) (nativePollBatch, error) {
		return nativePollBatch{events: []normalizedLeadEvent{}, imapCursor: &domain.IMAPCursor{Validity: 7, LastUID: 5}}, nil
	}
	if w := channelPost(t, s.handleChannelPoll, c.ID, map[string]any{"confirm": true}); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	prior, e := s.store.GetIMAPCursor(ctx, c.ID)
	if e != nil || prior == nil || prior.Validity != 7 || prior.LastUID != 5 {
		t.Fatal("empty inbox cursor missing", e)
	}
	raw := []normalizedLeadEvent{{ExternalID: "imap:7:6", RequestSummary: "Synthetic email"}}
	events, e := normalizeChannelEvents(raw)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.store.ImportChannelLeadsWithCursor(ctx, c.ID, "imap_poll", "email", events, &domain.IMAPCursor{Validity: 7, LastUID: 6}); e != nil {
		t.Fatal(e)
	}
	raw[0].RequestSummary = "Changed"
	events, e = normalizeChannelEvents(raw)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.store.ImportChannelLeadsWithCursor(ctx, c.ID, "imap_poll", "email", events, &domain.IMAPCursor{Validity: 7, LastUID: 7}); e == nil {
		t.Fatal("conflicting email accepted")
	}
	prior, e = s.store.GetIMAPCursor(ctx, c.ID)
	if e != nil || prior.LastUID != 6 {
		t.Fatal("cursor advanced despite rollback")
	}
	leads, e := s.store.ListInboundLeads(ctx, "new", 10, 0, c.ID)
	if e != nil || len(leads) != 1 || leads[0].ConsentAt != nil {
		t.Fatal("wrong persisted email", e)
	}
}

func TestIMAPReadOnlyProtocolAndIncrementalCursor(t *testing.T) {
	for _, incremental := range []bool{false, true} {
		t.Run(fmt.Sprint(incremental), func(t *testing.T) {
			peer, conn := net.Pipe()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			defer peer.Close()
			done := make(chan error, 1)
			commands := make(chan []string, 1)
			go func() {
				defer peer.Close()
				var seen []string
				defer func() { commands <- seen }()
				write := func(format string, a ...any) error { _, e := fmt.Fprintf(peer, format, a...); return e }
				if e := write("* OK [CAPABILITY IMAP4rev1] fixture ready\r\n"); e != nil {
					done <- e
					return
				}
				rd := bufio.NewReader(peer)
				for {
					line, e := rd.ReadString('\n')
					if e != nil {
						done <- nil
						return
					}
					line = strings.TrimSpace(line)
					seen = append(seen, line)
					fields := strings.Fields(line)
					if len(fields) < 2 {
						done <- fmt.Errorf("bad command")
						return
					}
					tag, verb := fields[0], strings.ToUpper(fields[1])
					switch verb {
					case "CAPABILITY":
						e = write("* CAPABILITY IMAP4rev1\r\n%s OK capability\r\n", tag)
					case "LOGIN":
						e = write("%s OK login\r\n", tag)
					case "EXAMINE":
						count, next := 2, 44
						if incremental {
							count, next = 3, 45
						}
						e = write("* FLAGS (\\Seen)\r\n* %d EXISTS\r\n* 0 RECENT\r\n* OK [UIDVALIDITY 77] valid\r\n* OK [UIDNEXT %d] next\r\n* OK [PERMANENTFLAGS ()] read only\r\n%s OK [READ-ONLY] selected\r\n", count, next, tag)
					case "UID":
						if len(fields) > 2 && strings.EqualFold(fields[2], "SEARCH") {
							if !strings.Contains(line, "44") {
								done <- fmt.Errorf("wrong UID search")
								return
							}
							e = write("* SEARCH 44\r\n%s OK search\r\n", tag)
							break
						}
						fallthrough
					case "FETCH":
						if !strings.Contains(strings.ToUpper(line), "BODY.PEEK[]<0.65536>") {
							done <- fmt.Errorf("fetch is not bounded PEEK")
							return
						}
						raw := "From: Synthetic <fixture@example.test>\r\nSubject: Repair request\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=fixture\r\n\r\n--fixture\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nPaint the room\r\n--fixture\r\nContent-Type: text/plain; name=secret.txt\r\nContent-Disposition: attachment; filename=secret.txt\r\n\r\nATTACHMENT MUST NOT BE IMPORTED\r\n--fixture--\r\n"
						raw2 := "From: fixture@example.test\r\nSubject: HTML request\r\nContent-Type: text/html; charset=utf-8\r\n\r\n<div>Replace &amp; repair</div><script>hidden</script>"
						date := time.Now().UTC().Format("02-Jan-2006 15:04:05 -0700")
						emit := func(seq, uid int, body string) error {
							return write("* %d FETCH (UID %d INTERNALDATE \"%s\" BODY[]<0> {%d}\r\n%s)\r\n", seq, uid, date, len(body), body)
						}
						if incremental {
							e = emit(3, 44, raw)
						} else {
							e = emit(1, 42, raw)
							if e == nil {
								e = emit(2, 43, raw2)
							}
						}
						if e == nil {
							e = write("%s OK fetch\r\n", tag)
						}
					default:
						done <- fmt.Errorf("unexpected IMAP command %s", verb)
						return
					}
					if e != nil {
						done <- e
						return
					}
				}
			}()
			var prior *domain.IMAPCursor
			if incremental {
				prior = &domain.IMAPCursor{Validity: 77, LastUID: 43}
			}
			batch, e := readIMAPBatch(ctx, conn, "fixture@example.test", "synthetic-app-password", prior)
			if e != nil {
				t.Fatal(e)
			}
			expectedCount, expectedUID := 2, uint32(43)
			if incremental {
				expectedCount, expectedUID = 1, 44
			}
			if len(batch.events) != expectedCount || batch.imapCursor.LastUID != expectedUID || batch.imapCursor.Validity != 77 {
				t.Fatal("wrong cursor or count", batch.imapCursor, len(batch.events))
			}
			if !strings.Contains(batch.events[0].OriginalContent, "Paint the room") || strings.Contains(batch.events[0].OriginalContent, "ATTACHMENT") || batch.events[0].ContactEmail != "fixture@example.test" {
				t.Fatal("wrong MIME extraction")
			}
			if !incremental && batch.events[1].OriginalContent != "Replace & repair" {
				t.Fatal("wrong HTML text extraction", batch.events[1].OriginalContent)
			}
			select {
			case e = <-done:
				if e != nil {
					t.Fatal(e)
				}
			case <-ctx.Done():
				t.Fatal("IMAP fixture did not close")
			}
			seen := <-commands
			for _, line := range seen {
				if strings.Contains(line, " STORE ") || strings.Contains(line, " EXPUNGE ") || strings.Contains(line, " SELECT ") {
					t.Fatal("unexpected mailbox mutation")
				}
			}
		})
	}
}

func TestIMAPSearchBoundedRange(t *testing.T) {
	set := imap.UIDSet{{Start: 2, Stop: 1 << 31}}
	uids, more, e := firstIMAPUIDs(&imap.SearchData{All: set}, 1, 1<<31)
	if e != nil || !more || len(uids) != nativeBatchLimit || uids[0] != 2 || uids[len(uids)-1] != 31 {
		t.Fatal("unbounded search expansion")
	}
	if _, _, e = firstIMAPUIDs(&imap.SearchData{All: set}, 2, 1<<31); e == nil {
		t.Fatal("old UID accepted")
	}
}

func TestNativeCredentialAndResponseNeverExposeSecret(t *testing.T) {
	s := testServer(t)
	defer s.store.Close()
	c := fixtureChannel(t, s, "email", "fixture@example.test", "imap_poll", "imap.example.test")
	if w := channelPost(t, s.handleChannelSettings, c.ID, map[string]any{"enabled": true, "confirm": true}); w.Code != 409 {
		t.Fatal("enabled without password")
	}
	if validNativeCredential("telegram_bot", "not-a-token") || validNativeCredential("imap_poll", "bad\npassword") {
		t.Fatal("unsafe credential accepted")
	}
	s.inboundCredential = func(string) (string, error) { return "synthetic-password-never-returned", nil }
	enableChannel(t, s, c)
	s.nativeInboundFetcher = func(context.Context, *domain.InboundChannel, string) (nativePollBatch, error) {
		return nativePollBatch{}, fmt.Errorf("synthetic-password-never-returned")
	}
	w := channelPost(t, s.handleChannelPoll, c.ID, map[string]any{"confirm": true})
	if w.Code != 502 || strings.Contains(w.Body.String(), "synthetic-password-never-returned") {
		t.Fatal("provider error leaked")
	}
	var body map[string]any
	if json.Unmarshal(w.Body.Bytes(), &body) != nil {
		t.Fatal("bad error response")
	}
}
