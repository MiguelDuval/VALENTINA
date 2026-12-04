package api

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/scrypster/huginn/internal/valentina/domain"
)

// prepareCompany validates operator-entered organization metadata only.
// This does not fetch the website, merge records, or grant source permissions.
func prepareCompany(c *domain.Company) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || utf8.RuneCountInString(c.Name) > 200 || strings.IndexFunc(c.Name, unicode.IsControl) >= 0 {
		return errors.New("company name required (1-200 characters)")
	}
	if c.Website != nil {
		raw := strings.TrimSpace(*c.Website)
		if raw == "" {
			c.Website = nil
		} else {
			u, err := url.Parse(raw)
			if err != nil || len(raw) > 2048 || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Opaque != "" || strings.IndexFunc(raw, unicode.IsControl) >= 0 {
				return errors.New("company website must be an HTTP(S) URL without credentials")
			}
			website := u.String()
			host := strings.ToLower(u.Hostname())
			c.Website = &website
			c.Domain = &host
		}
	}
	if c.Domain != nil && (len(*c.Domain) > 253 || strings.IndexFunc(*c.Domain, unicode.IsControl) >= 0) {
		return errors.New("invalid company domain")
	}
	if c.Notes != nil && utf8.RuneCountInString(*c.Notes) > 4000 {
		return errors.New("company notes too long")
	}
	if len(c.IndustryTags) > 30 {
		return errors.New("too many company industry tags")
	}
	tags := make([]string, 0, len(c.IndustryTags))
	seen := map[string]bool{}
	for _, tag := range c.IndustryTags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if utf8.RuneCountInString(tag) > 100 || strings.IndexFunc(tag, unicode.IsControl) >= 0 {
			return errors.New("invalid company industry tag")
		}
		k := strings.ToLower(tag)
		if !seen[k] {
			seen[k] = true
			tags = append(tags, tag)
		}
	}
	c.IndustryTags = tags
	if c.Location != nil {
		for _, v := range []*string{c.Location.Municipality, c.Location.Province, c.Location.AutonomousCommunity, c.Location.LocationText} {
			if v != nil && (utf8.RuneCountInString(*v) > 250 || strings.IndexFunc(*v, unicode.IsControl) >= 0) {
				return errors.New("company location too long or invalid")
			}
		}
		if c.Location.CountryCode != nil {
			code := strings.ToUpper(strings.TrimSpace(*c.Location.CountryCode))
			if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' {
				return errors.New("invalid company country code")
			}
			c.Location.CountryCode = &code
		}
	}
	return nil
}
