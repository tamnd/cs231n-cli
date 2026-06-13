package cs231n_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/cs231n-cli/cs231n"
)

// minScheduleHTML is a minimal excerpt with two real lectures, one section
// divider, and one discussion row — mirroring the actual cs231n.stanford.edu
// schedule table structure.
const minScheduleHTML = `<!DOCTYPE html>
<html>
<body>
<table class="table">
<tr class="active">
  <th>Date</th>
  <th>Description</th>
  <th>Course Materials</th>
  <th>Events</th>
  <th>Deadlines</th>
</tr>
<!-- Lecture 1 -->
<tr>
  <td>Mar 31</td>
  <td>
    <b>Lecture 1: Introduction</b> <br>
    Computer vision overview <br>
    [<a href="https://cs231n.stanford.edu/slides/2026/lecture_1.pdf" target="_blank">slides</a>]
  </td>
  <td>
  </td>
  <td></td>
  <td></td>
</tr>
<tr class='info'>
  <td>———</td>
  <td><b>Deep Learning Basics</b></td>
  <td></td>
  <td></td>
  <td></td>
</tr>
<!-- Lecture 2 -->
<tr>
  <td>Apr 02</td>
  <td>
    <b>Lecture 2: Image Classification with Linear Classifiers</b> <br>
    The data-driven approach<br>
    [<a href="https://cs231n.stanford.edu/slides/2026/lecture_2.pdf" target="_blank">slides</a>]
  </td>
  <td>
    <a href="https://cs231n.github.io/classification/" target="_blank">Image Classification Problem</a><br>
    <a href="https://cs231n.github.io/linear-classify/" target="_blank">Linear Classification</a><br>
  </td>
  <td></td>
  <td></td>
</tr>
<tr class='warning'>
  <td>Apr 03</td>
  <td>
    Python / Numpy Review Session
  </td>
  <td></td>
  <td></td>
  <td></td>
</tr>
</table>
</body>
</html>`

func newTestServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request missing User-Agent")
		}
		_, _ = w.Write([]byte(body))
	}))
}

func newTestClient(baseURL string) *cs231n.Client {
	cfg := cs231n.DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	cfg.Retries = 0
	cfg.Timeout = 5 * time.Second
	return cs231n.NewClient(cfg)
}

func TestLectures(t *testing.T) {
	srv := newTestServer(t, minScheduleHTML)
	defer srv.Close()

	c := newTestClient(srv.URL)
	lectures, err := c.Lectures(context.Background(), 0)
	if err != nil {
		t.Fatalf("Lectures: %v", err)
	}

	// Should have 2 real lectures (divider and discussion session filtered out)
	if len(lectures) != 2 {
		t.Fatalf("got %d lectures, want 2", len(lectures))
	}

	l0 := lectures[0]
	if !strings.Contains(l0.Title, "Introduction") {
		t.Errorf("lecture 0 title = %q, want Introduction", l0.Title)
	}
	if l0.Date != "Mar 31" {
		t.Errorf("lecture 0 date = %q, want Mar 31", l0.Date)
	}
	if l0.Slides == "" {
		t.Error("lecture 0 slides URL is empty")
	}
	if l0.Number != 1 {
		t.Errorf("lecture 0 number = %d, want 1", l0.Number)
	}

	l1 := lectures[1]
	if !strings.Contains(l1.Title, "Image Classification") {
		t.Errorf("lecture 1 title = %q, want Image Classification", l1.Title)
	}
	if l1.Notes == "" {
		t.Error("lecture 1 notes URL is empty")
	}
	if l1.Number != 2 {
		t.Errorf("lecture 1 number = %d, want 2", l1.Number)
	}
}

func TestLecturesLimit(t *testing.T) {
	srv := newTestServer(t, minScheduleHTML)
	defer srv.Close()

	c := newTestClient(srv.URL)
	lectures, err := c.Lectures(context.Background(), 1)
	if err != nil {
		t.Fatalf("Lectures: %v", err)
	}
	if len(lectures) != 1 {
		t.Fatalf("got %d lectures with limit 1, want 1", len(lectures))
	}
}

func TestSearch(t *testing.T) {
	srv := newTestServer(t, minScheduleHTML)
	defer srv.Close()

	c := newTestClient(srv.URL)
	results, err := c.Search(context.Background(), "classification", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if !strings.Contains(results[0].Title, "Classification") {
		t.Errorf("result title = %q, want Classification", results[0].Title)
	}
}

func TestSearchNoMatch(t *testing.T) {
	srv := newTestServer(t, minScheduleHTML)
	defer srv.Close()

	c := newTestClient(srv.URL)
	results, err := c.Search(context.Background(), "zzznomatch", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("got %d results for no-match query, want 0", len(results))
	}
}

func TestRetryOn503(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(minScheduleHTML))
	}))
	defer srv.Close()

	cfg := cs231n.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	cfg.Timeout = 10 * time.Second
	c := cs231n.NewClient(cfg)

	_, err := c.Lectures(context.Background(), 0)
	if err != nil {
		t.Fatalf("expected retry to succeed: %v", err)
	}
	if hits < 3 {
		t.Errorf("expected at least 3 hits, got %d", hits)
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := cs231n.DefaultConfig()
	if cfg.BaseURL == "" {
		t.Error("DefaultConfig BaseURL is empty")
	}
	if cfg.UserAgent == "" {
		t.Error("DefaultConfig UserAgent is empty")
	}
	if cfg.Retries <= 0 {
		t.Error("DefaultConfig Retries should be > 0")
	}
}
