package api

import (
	"errors"
	"net"
	"net/url"
	"path"
	"strings"

	"github.com/scrypster/huginn/internal/valentina/domain"
)

// Register a pending profile only. No network request or implicit review.
func prepareSourceRegistration(src *domain.Source) error {
	src.Name, src.Publisher = strings.TrimSpace(src.Name), strings.TrimSpace(src.Publisher)
	if src.Name == "" || src.Publisher == "" || len(src.Name) > 500 || len(src.Publisher) > 500 {
		return errors.New("source name and publisher required")
	}
	if src.ApprovalStatus != "" && src.ApprovalStatus != "pending_review" {
		return errors.New("new source must be pending_review")
	}
	src.ApprovalStatus = "pending_review"
	src.ApprovalReason, src.TermsReviewedAt, src.RobotsReviewedAt, src.LastReviewedAt = nil, nil, nil, nil
	method := strings.ToLower(strings.TrimSpace(src.RetrievalMethod))
	if endpoint := searchEndpoint(method); endpoint != "" {
		return prepareSearchSource(src, method, endpoint)
	}
	if method == "publisher_page" {
		if src.SourceType != "html" || src.AuthenticationRequired || src.CredentialReference != nil {
			return errors.New("publisher page must be public HTML")
		}
		u, e := publicSourceURL(strings.TrimSpace(src.BaseURL))
		if e != nil || u.Path == "" || strings.ContainsAny(u.Path, "\\\\%") || u.RawPath != "" || path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") && u.Path != "/" {
			return errors.New("exact unambiguous HTTPS publisher URL required")
		}
		if src.TermsURL == nil {
			return errors.New("source terms URL required")
		}
		terms := strings.TrimSpace(*src.TermsURL)
		if _, e = publicSourceURL(terms); e != nil {
			return errors.New("valid HTTPS source terms URL required")
		}
		src.TermsURL = &terms
		src.BaseURL = u.String()
		src.AllowedHosts = []string{strings.ToLower(u.Hostname())}
		src.AllowedPathPrefixes = []string{path.Clean(u.Path)}
		src.RetrievalMethod = method
		src.AllowedFields = []string{"title", "original_text", "linked_url"}
		src.ProhibitedFields = []string{"credentials", "private_data"}
		daily := 4
		src.RateLimits = domain.SourceRateLimits{MinimumIntervalSeconds: 900, MaxParallelRequests: 1, DailyRequestLimit: &daily, TimeoutSeconds: 30, MaxResponseBytes: 512 * 1024}
		return nil
	}
	if method != "rss" && method != "atom" {
		if src.SourceType == "" || method == "" || src.BaseURL == "" {
			return errors.New("source type, retrieval method and URL required")
		}
		return nil // Other profiles are not runnable by the current manual adapter.
	}
	if src.SourceType != method || src.AuthenticationRequired || src.CredentialReference != nil {
		return errors.New("manual feed must be public RSS or Atom without credentials")
	}
	src.BaseURL = strings.TrimSpace(src.BaseURL)
	u, err := publicSourceURL(src.BaseURL)
	if err != nil {
		return err
	}
	if u.Path == "" || u.Path == "/" || path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") ||
		strings.ContainsAny(u.Path, "\\%") || u.RawPath != "" {
		return errors.New("feed URL requires a concrete, unambiguous path")
	}
	if src.TermsURL == nil {
		return errors.New("source terms URL required")
	}
	terms := strings.TrimSpace(*src.TermsURL)
	if _, err := publicSourceURL(terms); err != nil {
		return errors.New("valid HTTPS source terms URL required")
	}
	src.TermsURL = &terms
	src.AllowedHosts = []string{strings.ToLower(u.Hostname())}
	src.AllowedPathPrefixes = []string{path.Clean(u.Path)}
	src.RetrievalMethod = method
	src.AllowedFields = []string{"title", "summary", "link", "published_at"}
	src.ProhibitedFields = []string{"credentials", "private_data"}
	if err := domain.ValidateResearchLimits(src.RateLimits); err != nil {
		return err
	}
	l := src.RateLimits
	if l.MaxParallelRequests != 1 || l.DailyRequestLimit == nil || *l.DailyRequestLimit > 48 ||
		l.MinimumIntervalSeconds < 60 || l.TimeoutSeconds > 60 || l.MaxResponseBytes > 16*1024*1024 {
		return errors.New("source limits out of supported onboarding range")
	}
	return nil
}

func publicSourceURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 4096 || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.Opaque != "" || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return nil, errors.New("public HTTPS URL without credentials required")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !strings.Contains(host, ".") || net.ParseIP(host) != nil || strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".internal") {
		return nil, errors.New("public DNS hostname required")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, errors.New("invalid URL query")
	}
	for key := range q {
		switch strings.ToLower(key) {
		case "token", "key", "api_key", "apikey", "access_token", "password", "secret", "auth", "signature", "sig":
			return nil, errors.New("credentials in source URL are not allowed")
		}
	}
	return u, nil
}
