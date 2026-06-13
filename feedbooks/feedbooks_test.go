package feedbooks_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/feedbooks-cli/feedbooks"
)

const fixtureOne = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"
      xmlns:dc="http://purl.org/dc/elements/1.1/"
      xmlns:opds="http://opds-spec.org/2010/catalog">
  <title>Test Feed</title>
  <entry>
    <id>https://www.feedbooks.com/book/42</id>
    <title>The Great Test</title>
    <author><name>Jane Doe</name></author>
    <updated>2024-01-15T12:00:00Z</updated>
    <summary>A fixture summary.</summary>
    <dc:language>en</dc:language>
    <dc:publisher>Public Domain Press</dc:publisher>
    <category term="FBFIC000000" label="Fiction"/>
    <link rel="http://opds-spec.org/acquisition"
          href="/item/42.epub" type="application/epub+zip"/>
    <link rel="http://opds-spec.org/image"
          href="/covers/42.jpg"/>
    <link rel="alternate" href="/book/42"/>
  </entry>
</feed>`

const fixtureTwo = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"
      xmlns:dc="http://purl.org/dc/elements/1.1/">
  <title>Recent Feed</title>
  <entry>
    <id>https://www.feedbooks.com/book/99</id>
    <title>Recent Book</title>
    <author><name>John Smith</name></author>
    <updated>2024-03-01T00:00:00Z</updated>
    <summary>A recent book.</summary>
    <dc:language>fr</dc:language>
    <dc:publisher>French Press</dc:publisher>
    <category term="FBNF000000" label="Non-Fiction"/>
    <link rel="http://opds-spec.org/acquisition" href="/item/99.epub" type="application/epub+zip"/>
    <link rel="http://opds-spec.org/image" href="/covers/99.jpg"/>
  </entry>
</feed>`

const fixtureSearch = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"
      xmlns:dc="http://purl.org/dc/elements/1.1/">
  <title>Search Results</title>
  <entry>
    <id>https://www.feedbooks.com/book/10</id>
    <title>Adventures of Sherlock Holmes</title>
    <author><name>Arthur Conan Doyle</name></author>
    <updated>2020-03-01T00:00:00Z</updated>
    <summary>Classic detective stories.</summary>
    <dc:language>en</dc:language>
    <link rel="http://opds-spec.org/acquisition" href="/item/10.epub" type="application/epub+zip"/>
    <link rel="http://opds-spec.org/image" href="/covers/10.jpg"/>
  </entry>
</feed>`

const fixtureFeatured = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Featured</title>
  <entry>
    <id>https://www.feedbooks.com/book/7</id>
    <title>Featured Book</title>
    <author><name>Unknown Author</name></author>
    <updated>2024-06-01T00:00:00Z</updated>
    <summary>A featured pick.</summary>
    <link rel="http://opds-spec.org/acquisition" href="/item/7.epub" type="application/epub+zip"/>
    <link rel="http://opds-spec.org/image" href="/covers/7.jpg"/>
  </entry>
</feed>`

const fixtureEmpty = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Empty Feed</title>
</feed>`

func newClient(t *testing.T, ts *httptest.Server) *feedbooks.Client {
	t.Helper()
	cfg := feedbooks.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return feedbooks.NewClient(cfg)
}

func TestTop(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/books/top.atom") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(fixtureOne))
	}))
	defer ts.Close()

	c := newClient(t, ts)
	books, err := c.Top(context.Background(), "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 1 {
		t.Fatalf("got %d books, want 1", len(books))
	}
	b := books[0]
	if b.ID != 42 {
		t.Errorf("id = %d, want 42", b.ID)
	}
	if b.Title != "The Great Test" {
		t.Errorf("title = %q", b.Title)
	}
	if b.Author != "Jane Doe" {
		t.Errorf("author = %q", b.Author)
	}
	if b.DownloadURL != "/item/42.epub" {
		t.Errorf("download_url = %q", b.DownloadURL)
	}
	if b.PageURL != "/book/42" {
		t.Errorf("page_url = %q", b.PageURL)
	}
}

func TestRecent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/books/recent.atom") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(fixtureTwo))
	}))
	defer ts.Close()

	c := newClient(t, ts)
	books, err := c.Recent(context.Background(), "fr")
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 1 {
		t.Fatalf("got %d books, want 1", len(books))
	}
	b := books[0]
	if b.ID != 99 {
		t.Errorf("id = %d, want 99", b.ID)
	}
	if b.Language != "fr" {
		t.Errorf("language = %q, want fr", b.Language)
	}
	if b.Publisher != "French Press" {
		t.Errorf("publisher = %q", b.Publisher)
	}
	if b.Genre != "Non-Fiction" {
		t.Errorf("genre = %q, want Non-Fiction", b.Genre)
	}
}

func TestSearch(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search.atom" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query().Get("query")
		if q == "" {
			http.Error(w, "missing query", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(fixtureSearch))
	}))
	defer ts.Close()

	c := newClient(t, ts)
	books, err := c.Search(context.Background(), "sherlock holmes", "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 1 {
		t.Fatalf("got %d books, want 1", len(books))
	}
	b := books[0]
	if b.ID != 10 {
		t.Errorf("id = %d, want 10", b.ID)
	}
	if b.Author != "Arthur Conan Doyle" {
		t.Errorf("author = %q", b.Author)
	}
}

func TestFeatured(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/featured.atom" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(fixtureFeatured))
	}))
	defer ts.Close()

	c := newClient(t, ts)
	books, err := c.Featured(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 1 {
		t.Fatalf("got %d books, want 1", len(books))
	}
	b := books[0]
	if b.ID != 7 {
		t.Errorf("id = %d, want 7", b.ID)
	}
	// No dc:language in featured fixture — should be empty string
	if b.Language != "" {
		t.Errorf("language = %q, want empty", b.Language)
	}
}

func TestEmptyFeed(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(fixtureEmpty))
	}))
	defer ts.Close()

	c := newClient(t, ts)
	books, err := c.Featured(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 0 {
		t.Errorf("got %d books, want 0", len(books))
	}
}

func TestRetryOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(fixtureEmpty))
	}))
	defer ts.Close()

	cfg := feedbooks.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := feedbooks.NewClient(cfg)

	start := time.Now()
	_, err := c.Featured(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestCoverURL(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(fixtureOne))
	}))
	defer ts.Close()

	c := newClient(t, ts)
	books, err := c.Top(context.Background(), "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(books) == 0 {
		t.Fatal("no books")
	}
	if books[0].CoverURL != "/covers/42.jpg" {
		t.Errorf("cover_url = %q, want /covers/42.jpg", books[0].CoverURL)
	}
}
