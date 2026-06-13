// Package cs231n is the library behind the cs231n command line:
// the HTTP client, request shaping, and the typed data models for the
// Stanford CS231n Convolutional Neural Networks for Visual Recognition course.
package cs231n

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to the course website.
const DefaultUserAgent = "cs231n/dev (+https://github.com/tamnd/cs231n-cli)"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://cs231n.stanford.edu",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the CS231n course website over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Lecture is a single lecture row from the schedule.
type Lecture struct {
	Number int    `json:"number"`
	Date   string `json:"date"`
	Title  string `json:"title"`
	Slides string `json:"slides"`
	Notes  string `json:"notes"`
	Video  string `json:"video"`
}

// Lectures fetches /schedule.html and returns parsed lecture rows.
// limit <= 0 returns all.
func (c *Client) Lectures(ctx context.Context, limit int) ([]Lecture, error) {
	rawURL := c.cfg.BaseURL + "/schedule.html"
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("lectures: %w", err)
	}
	lectures := parseSchedule(string(body), c.cfg.BaseURL)
	if limit > 0 && limit < len(lectures) {
		lectures = lectures[:limit]
	}
	return lectures, nil
}

// Search filters lectures whose Title contains query (case-insensitive).
// limit <= 0 returns all matches.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Lecture, error) {
	all, err := c.Lectures(ctx, 0)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var out []Lecture
	for _, l := range all {
		if strings.Contains(strings.ToLower(l.Title), q) {
			out = append(out, l)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// ─── HTTP ────────────────────────────────────────────────────────────────────

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,*/*")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// ─── HTML parsing ─────────────────────────────────────────────────────────────

// parseSchedule parses the schedule HTML and returns lectures.
// Uses only stdlib strings — no golang.org/x/net/html.
//
// The CS231n schedule is a Bootstrap table where each row is one of:
//   - header row (has <th>)
//   - section divider row (class='info', date cell contains "———")
//   - section row (class='warning') — discussion/review sessions
//   - lecture row (plain <tr>, date is "Mon DD", bold title starts with "Lecture N:")
func parseSchedule(html, baseURL string) []Lecture {
	var lectures []Lecture
	num := 1

	rows := splitTR(html)
	for _, row := range rows {
		// Skip header rows
		if strings.Contains(row, "<th") {
			continue
		}

		// Extract all <td> cells
		cells := splitTD(row)
		if len(cells) < 2 {
			continue
		}

		// First cell: date
		date := cleanText(stripHTMLTags(cells[0]))
		if date == "" || date == "———" {
			continue
		}

		// Second cell: description — must contain a bold "Lecture N:" title
		descCell := cells[1]
		title := extractLectureTitle(descCell)
		if title == "" {
			continue
		}

		// Gather all slide URLs from the description cell
		slides := extractFirstHref(descCell, baseURL)

		// Third cell (index 2): course materials / notes
		notes := ""
		if len(cells) >= 3 {
			notes = extractFirstHref(cells[2], baseURL)
		}

		lectures = append(lectures, Lecture{
			Number: num,
			Date:   date,
			Title:  title,
			Slides: slides,
			Notes:  notes,
			Video:  "", // Videos are behind Canvas; no public direct URL
		})
		num++
	}
	return lectures
}

// splitTR splits html into individual <tr>...</tr> blocks.
func splitTR(html string) []string {
	var rows []string
	for {
		start := strings.Index(html, "<tr")
		if start == -1 {
			break
		}
		end := strings.Index(html[start:], "</tr>")
		if end == -1 {
			break
		}
		rows = append(rows, html[start:start+end+5])
		html = html[start+end+5:]
	}
	return rows
}

// stripComments removes HTML comments <!-- ... --> from s.
func stripComments(s string) string {
	var b strings.Builder
	for {
		start := strings.Index(s, "<!--")
		if start == -1 {
			b.WriteString(s)
			break
		}
		b.WriteString(s[:start])
		end := strings.Index(s[start:], "-->")
		if end == -1 {
			break
		}
		s = s[start+end+3:]
	}
	return b.String()
}

// splitTD returns the inner HTML of each <td>...</td> in a row.
func splitTD(row string) []string {
	row = stripComments(row)
	var cells []string
	s := row
	for {
		start := strings.Index(s, "<td")
		if start == -1 {
			break
		}
		// find end of opening <td...>
		gtIdx := strings.Index(s[start:], ">")
		if gtIdx == -1 {
			break
		}
		contentStart := start + gtIdx + 1
		// find closing </td>
		end := strings.Index(s[contentStart:], "</td>")
		if end == -1 {
			// some rows use <td> without </td>; grab to next <td or </tr>
			nextTD := strings.Index(s[contentStart:], "<td")
			nextTR := strings.Index(s[contentStart:], "</tr>")
			cut := len(s) - contentStart
			if nextTD != -1 && nextTD < cut {
				cut = nextTD
			}
			if nextTR != -1 && nextTR < cut {
				cut = nextTR
			}
			cells = append(cells, s[contentStart:contentStart+cut])
			s = s[contentStart+cut:]
			continue
		}
		cells = append(cells, s[contentStart:contentStart+end])
		s = s[contentStart+end+5:]
	}
	return cells
}

// extractLectureTitle returns the cleaned text of the bold <b>Lecture N: ...</b>
// tag if present, otherwise empty string.
func extractLectureTitle(cell string) string {
	// Look for <b>Lecture
	idx := strings.Index(cell, "<b>")
	if idx == -1 {
		return ""
	}
	open := idx + 3
	closeIdx := strings.Index(cell[open:], "</b>")
	if closeIdx == -1 {
		return ""
	}
	raw := cell[open : open+closeIdx]
	text := cleanText(stripHTMLTags(raw))
	// Must start with "Lecture " to exclude section/divider bold text
	if !strings.HasPrefix(text, "Lecture ") {
		return ""
	}
	return text
}

// extractFirstHref returns the first href found in cell, resolving relative URLs.
func extractFirstHref(cell, baseURL string) string {
	idx := strings.Index(cell, `href="`)
	if idx == -1 {
		return ""
	}
	start := idx + 6
	end := strings.Index(cell[start:], `"`)
	if end == -1 {
		return ""
	}
	href := cell[start : start+end]
	if href == "" {
		return ""
	}
	if !strings.HasPrefix(href, "http") && baseURL != "" {
		href = baseURL + "/" + strings.TrimPrefix(href, "/")
	}
	return href
}

// stripHTMLTags removes all HTML tags and decodes common entities.
func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '<':
			inTag = true
		case ch == '>':
			inTag = false
		case !inTag:
			b.WriteByte(ch)
		}
	}
	out := b.String()
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	out = strings.ReplaceAll(out, "&#39;", "'")
	out = strings.ReplaceAll(out, "&apos;", "'")
	out = strings.ReplaceAll(out, "&mdash;", "-")
	out = strings.ReplaceAll(out, "&ndash;", "-")
	return strings.TrimSpace(out)
}

// cleanText collapses whitespace in s.
func cleanText(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '\t'
	})
	for i, p := range parts {
		parts[i] = strings.Join(strings.Fields(p), " ")
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}
