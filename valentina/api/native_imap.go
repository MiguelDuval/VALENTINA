package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	messagemail "github.com/emersion/go-message/mail"
	"github.com/scrypster/huginn/internal/valentina/domain"
	"github.com/scrypster/huginn/internal/valentina/sourcepolicy"
)

const imapMessageBytes = 64 << 10
const imapConnectionBytes = 4 << 20

// One read goroutine owns the budget. The TLS connection is closed at the
// request deadline even if the server sends an incomplete IMAP response.
type boundedIMAPConn struct {
	net.Conn
	remaining int
}

func (c *boundedIMAPConn) Read(p []byte) (int, error) {
	if c.remaining <= 0 {
		return 0, errors.New("IMAP response budget exhausted")
	}
	if len(p) > c.remaining {
		p = p[:c.remaining]
	}
	n, err := c.Conn.Read(p)
	c.remaining -= n
	return n, err
}

func (s *Server) fetchIMAP(ctx context.Context, c *domain.InboundChannel, password string) (nativePollBatch, error) {
	if !validIMAPHost(c.Endpoint) || !validMailboxAccount(c.Account) || !validNativeCredential(c.Mode, password) {
		return nativePollBatch{}, errors.New("invalid mailbox configuration")
	}
	raw, err := sourcepolicy.DialApprovedPublicHost(ctx, c.Endpoint, "993")
	if err != nil {
		return nativePollBatch{}, errors.New("IMAP server unavailable")
	}
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	defer stop()
	conn := tls.Client(raw, &tls.Config{ServerName: c.Endpoint, MinVersion: tls.VersionTLS12})
	if err = conn.HandshakeContext(ctx); err != nil {
		return nativePollBatch{}, errors.New("IMAP TLS verification failed")
	}
	prior, err := s.store.GetIMAPCursor(ctx, c.ID)
	if err != nil {
		return nativePollBatch{}, errors.New("IMAP cursor unavailable")
	}
	return readIMAPBatch(ctx, &boundedIMAPConn{Conn: conn, remaining: imapConnectionBytes}, c.Account, password, prior)
}

func readIMAPBatch(ctx context.Context, conn net.Conn, account, password string, prior *domain.IMAPCursor) (nativePollBatch, error) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	client := imapclient.New(conn, nil)
	defer client.Close()
	if err := client.WaitGreeting(); err != nil {
		return nativePollBatch{}, errors.New("IMAP server unavailable")
	}
	if err := client.Login(account, password).Wait(); err != nil {
		return nativePollBatch{}, errors.New("IMAP authentication failed")
	}
	box, err := client.Select("INBOX", &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil || box.UIDValidity == 0 || box.UIDNext == 0 {
		return nativePollBatch{}, errors.New("IMAP mailbox metadata unavailable")
	}
	last := uint32(box.UIDNext) - 1
	batch := nativePollBatch{events: make([]normalizedLeadEvent, 0), imapCursor: &domain.IMAPCursor{Validity: box.UIDValidity, LastUID: last}}
	var set imap.NumSet
	initial := prior == nil || prior.Validity != box.UIDValidity
	if prior != nil && prior.Validity != box.UIDValidity {
		batch.warning = "imap_uidvalidity_changed"
	}
	if !initial && prior.LastUID > last {
		return nativePollBatch{}, errors.New("IMAP UID sequence regressed")
	}
	if box.NumMessages == 0 || (!initial && prior.LastUID == last) {
		return batch, nil
	}
	if initial {
		// Explicit bounded initial history; subsequent polls consume all new UIDs
		// in ascending, durable batches, even when an inbox was initially empty.
		first := uint32(1)
		if box.NumMessages > nativeBatchLimit {
			first = box.NumMessages - nativeBatchLimit + 1
		}
		var seq imap.SeqSet
		seq.AddRange(first, box.NumMessages)
		set = seq
	} else {
		var rangeSet imap.UIDSet
		rangeSet.AddRange(imap.UID(prior.LastUID+1), imap.UID(last))
		data, err := client.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{rangeSet}}, nil).Wait()
		if err != nil {
			return nativePollBatch{}, errors.New("IMAP UID search failed")
		}
		uids, more, err := firstIMAPUIDs(data, prior.LastUID, last)
		if err != nil {
			return nativePollBatch{}, err
		}
		if len(uids) == 0 {
			return batch, nil
		}
		if more {
			batch.imapCursor.LastUID = uint32(uids[len(uids)-1])
			batch.warning = "imap_more_available"
		}
		set = imap.UIDSetNum(uids...)
	}
	section := &imap.FetchItemBodySection{Peek: true, Partial: &imap.SectionPartial{Offset: 0, Size: imapMessageBytes}}
	cmd := client.Fetch(set, &imap.FetchOptions{UID: true, InternalDate: true, BodySection: []*imap.FetchItemBodySection{section}})
	defer cmd.Close()
	seen := map[imap.UID]bool{}
	for msg := cmd.Next(); msg != nil; msg = cmd.Next() {
		var uid imap.UID
		var received time.Time
		var raw []byte
		for item := msg.Next(); item != nil; item = msg.Next() {
			switch d := item.(type) {
			case imapclient.FetchItemDataUID:
				uid = d.UID
			case imapclient.FetchItemDataInternalDate:
				received = d.Time
			case imapclient.FetchItemDataBodySection:
				if d.Literal == nil || raw != nil {
					return nativePollBatch{}, errors.New("invalid IMAP message body")
				}
				raw, err = io.ReadAll(io.LimitReader(d.Literal, imapMessageBytes+1))
				if err != nil || len(raw) > imapMessageBytes {
					return nativePollBatch{}, errors.New("IMAP message exceeds budget")
				}
			}
		}
		if uid == 0 || seen[uid] || raw == nil || uint32(uid) > last || len(seen) >= nativeBatchLimit {
			return nativePollBatch{}, errors.New("invalid IMAP fetch response")
		}
		if wanted, ok := set.(imap.UIDSet); ok && !wanted.Contains(uid) {
			return nativePollBatch{}, errors.New("unexpected IMAP UID")
		}
		seen[uid] = true
		batch.events = append(batch.events, emailEvent(box.UIDValidity, uint32(uid), received, raw))
	}
	if err = cmd.Close(); err != nil {
		return nativePollBatch{}, errors.New("IMAP message fetch failed")
	}
	if requested, ok := set.(imap.UIDSet); ok {
		// Don't advance past a message that wasn't returned. A concurrently deleted
		// message will disappear from the next search and can then be passed.
		for _, r := range requested {
			for uid := r.Start; uid <= r.Stop; uid++ {
				if !seen[uid] {
					return nativePollBatch{}, errors.New("incomplete IMAP fetch; retry")
				}
				if uid == r.Stop {
					break
				}
			}
		}
	}
	if ctx.Err() != nil {
		return nativePollBatch{}, errors.New("IMAP request expired")
	}
	return batch, nil
}

// Don't expand a malicious compressed UID range into a giant slice.
func firstIMAPUIDs(data *imap.SearchData, previous, last uint32) ([]imap.UID, bool, error) {
	if data == nil {
		return nil, false, errors.New("invalid IMAP search response")
	}
	if data.All == nil {
		return nil, false, nil
	}
	set, ok := data.All.(imap.UIDSet)
	if !ok || set.Dynamic() {
		return nil, false, errors.New("invalid IMAP search response")
	}
	out := make([]imap.UID, 0, nativeBatchLimit)
	more := false
	var previousEnd uint32 = previous
	for _, r := range set {
		start, end := uint32(r.Start), uint32(r.Stop)
		if start <= previousEnd || end < start || end > last {
			return nil, false, errors.New("unexpected IMAP search range")
		}
		previousEnd = end
		if len(out) == nativeBatchLimit {
			more = true
			continue
		}
		for uid := start; uid <= end; uid++ {
			if len(out) == nativeBatchLimit {
				more = true
				break
			}
			out = append(out, imap.UID(uid))
			if uid == end {
				break
			}
		}
	}
	return out, more, nil
}

var emailHiddenHTML = regexp.MustCompile("(?is)<!--.*?-->|<(?:script|style)\\b[^>]*>.*?</(?:script|style)\\s*>")
var emailHTMLTags = regexp.MustCompile("(?s)<[^>]*>")

func emailHTMLText(value string) string {
	value = emailHiddenHTML.ReplaceAllString(value, " ")
	value = emailHTMLTags.ReplaceAllString(value, " ")
	return strings.Join(strings.Fields(html.UnescapeString(value)), " ")
}

func emailEvent(validity, uid uint32, received time.Time, raw []byte) normalizedLeadEvent {
	e := normalizedLeadEvent{ExternalID: fmt.Sprintf("imap:%d:%d", validity, uid)}
	if !received.IsZero() && !received.After(time.Now().Add(5*time.Minute)) {
		t := received.UTC()
		e.ReceivedAt = &t
	}
	// Only the subject, From, and bounded inline text are retained. Attachments,
	// URLs, HTML markup and embedded resources are never executed or retrieved.
	reader, err := messagemail.CreateReader(bytes.NewReader(raw))
	if reader != nil {
		defer reader.Close()
		subject, _ := reader.Header.Subject()
		e.RequestSummary = limitedText(subject, 1200, false)
		if from, err := reader.Header.AddressList("From"); err == nil && len(from) > 0 {
			e.ContactName = limitedText(from[0].Name, 200, false)
			e.ContactEmail = limitedText(from[0].Address, 320, false)
		}
		var plain, alternative string
		if err == nil {
			for count := 0; count < 64; count++ {
				part, err := reader.NextPart()
				if err != nil || part == nil {
					break
				}
				if _, ok := part.Header.(*messagemail.InlineHeader); !ok {
					continue
				}
				typ, params, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
				_, disp, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
				if params["name"] != "" || disp["filename"] != "" {
					continue
				}
				if typ == "" {
					typ = "text/plain"
				}
				if typ != "text/plain" && typ != "text/html" {
					continue
				}
				body, err := io.ReadAll(io.LimitReader(part.Body, imapMessageBytes))
				// A truncated multipart body may still contain readable text.
				if err != nil && len(body) == 0 {
					continue
				}
				value := string(body)
				if typ == "text/plain" && plain == "" {
					plain = value
				}
				if typ == "text/html" && alternative == "" {
					alternative = emailHTMLText(value)
				}
				if plain != "" {
					break
				}
			}
		}
		if plain == "" {
			plain = alternative
		}
		e.OriginalContent = limitedText(plain, 8000, true)
	}
	if e.OriginalContent != "" {
		if e.RequestSummary != "" {
			e.RequestSummary += "\n"
		}
		e.RequestSummary = limitedText(e.RequestSummary+e.OriginalContent, 2000, true)
	}
	if e.RequestSummary == "" {
		e.RequestSummary = "[Email text unavailable; review in the mailbox]"
	}
	return e
}
