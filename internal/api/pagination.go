package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// DefaultPerPage is the page size gv asks for when paginating.
const DefaultPerPage = 30

// maxPages is a safety stop so a server that never signals the end of a
// collection cannot spin forever.
const maxPages = 1000

var linkRE = regexp.MustCompile(`<([^>]+)>;\s*rel="([^"]+)"`)

// ParseLinkHeader extracts the rel -> URL pairs from an RFC 5988 Link header.
func ParseLinkHeader(header string) map[string]string {
	out := map[string]string{}
	for _, m := range linkRE.FindAllStringSubmatch(header, -1) {
		out[m[2]] = m[1]
	}
	return out
}

// nextPageURL decides where the next page lives.
//
// GitVerse documents page/per_page query parameters but not a Link header, so
// the header is used when present and otherwise the page number is incremented
// for as long as the server keeps returning full pages.
func nextPageURL(resp *http.Response, requestURL string, items, perPage int) string {
	raw, hasNext := ParseLinkHeader(resp.Header.Get("Link"))["next"]
	if hasNext && raw != "" {
		if abs := resolveLink(raw, requestURL); abs != "" && sameLinkHost(abs, requestURL) {
			return abs
		}
		// The server says another page exists, but the URL is not on this
		// API host (GitVerse uses https://gitverse.ru/public/api/...). A short
		// page must not hide that tail. Ask for the next page on the URL we
		// already called, with the same filters.
		if perPage > 0 {
			return incrementPage(requestURL, perPage)
		}
	}
	if perPage <= 0 || items < perPage {
		return ""
	}
	return incrementPage(requestURL, perPage)
}

func resolveLink(ref, base string) string {
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	if u.IsAbs() {
		return u.String()
	}
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return b.ResolveReference(u).String()
}

func incrementPage(requestURL string, perPage int) string {
	u, err := url.Parse(requestURL)
	if err != nil {
		return ""
	}
	q := u.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page == 0 {
		page = 1
	}
	q.Set("page", strconv.Itoa(page+1))
	// Keep the page-size parameter the endpoint actually documents. Labels
	// and projects use "limit"; sending "per_page" there is a 400.
	if q.Get("limit") != "" {
		q.Set("limit", strconv.Itoa(perPage))
		q.Del("per_page")
	} else {
		q.Set("per_page", strconv.Itoa(perPage))
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// sameLinkHost reports whether a Link URL is on the host we just called.
// GitVerse points "next" at https://gitverse.ru/public/api/..., which is not
// the API host. Following it would send the token off-origin.
func sameLinkHost(next, current string) bool {
	a, err1 := url.Parse(next)
	b, err2 := url.Parse(current)
	if err1 != nil || err2 != nil || a.Host == "" || b.Host == "" {
		return false
	}
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

// countJSONItems reports how many elements a JSON array holds. A non-array
// payload counts as zero, which stops pagination.
func countJSONItems(data []byte) int {
	var arr []json.RawMessage
	if err := json.Unmarshal(data, &arr); err != nil {
		return 0
	}
	return len(arr)
}

// PageFunc receives the raw body of each page. Returning false stops paginating.
type PageFunc func(body []byte, resp *http.Response) (bool, error)

// Paginate walks a collection endpoint, invoking fn once per page.
//
// limit caps the total number of items fetched; zero means no cap.
func (c *Client) Paginate(ctx context.Context, method, path string, limit int, fn PageFunc) error {
	perPage := DefaultPerPage
	next, err := c.ResolveURL(path)
	if err != nil {
		return err
	}
	if u, err := url.Parse(next); err == nil {
		if v := u.Query().Get("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				perPage = n
			}
		} else if v := u.Query().Get("per_page"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				perPage = n
			}
		} else if limit > 0 && limit < DefaultPerPage {
			q := u.Query()
			perPage = limit
			q.Set("per_page", strconv.Itoa(perPage))
			u.RawQuery = q.Encode()
			next = u.String()
		}
	}

	fetched := 0
	for page := 0; next != "" && page < maxPages; page++ {
		req, err := c.NewRequest(ctx, method, next, nil)
		if err != nil {
			return err
		}
		resp, err := c.Do(req)
		if err != nil {
			if resp != nil {
				resp.Body.Close()
			}
			return err
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}

		items := countJSONItems(body)
		fetched += items

		keepGoing, err := fn(body, resp)
		if err != nil {
			return err
		}
		if !keepGoing {
			return nil
		}
		if limit > 0 && fetched >= limit {
			return nil
		}
		// After a same-origin redirect, resp.Request is the final request.
		// A relative next link must stay on that path, not the path we first asked for.
		pageURL := req.URL.String()
		if resp.Request != nil && resp.Request.URL != nil {
			pageURL = resp.Request.URL.String()
		}
		next = nextPageURL(resp, pageURL, items, perPage)
	}
	return nil
}

// ListAll collects every page of a JSON array endpoint into a single slice.
// limit caps the result; zero means no cap.
func ListAll[T any](ctx context.Context, c *Client, path string, limit int) ([]T, error) {
	var out []T
	err := c.Paginate(ctx, http.MethodGet, path, limit, func(body []byte, _ *http.Response) (bool, error) {
		var page []T
		if err := json.Unmarshal(body, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		if limit > 0 && len(out) >= limit {
			out = out[:limit]
			return false, nil
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
