// Package feedbooks is the library behind the fdb command: the HTTP client,
// request shaping, and the typed data models for Feedbooks.
//
// The OPDS Atom feeds are public and require no authentication or API key.
// Parse with encoding/xml only — no external XML or HTML libraries.
package feedbooks

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to Feedbooks.
const DefaultUserAgent = "fdb/dev (+https://github.com/tamnd/feedbooks-cli)"

// ErrNotFound is returned when the server responds with 404.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters for Client.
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
		BaseURL:   "https://www.feedbooks.com",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   15 * time.Second,
	}
}

// Client talks to the Feedbooks OPDS API.
type Client struct {
	httpClient *http.Client
	cfg        Config
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client configured by cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		cfg:        cfg,
	}
}

// Top returns the top public-domain books in the given language.
func (c *Client) Top(ctx context.Context, lang string) ([]Book, error) {
	u := c.cfg.BaseURL + "/books/top.atom?lang=" + url.QueryEscape(lang)
	return c.getAtom(ctx, u)
}

// Recent returns the newest public-domain books in the given language.
func (c *Client) Recent(ctx context.Context, lang string) ([]Book, error) {
	u := c.cfg.BaseURL + "/books/recent.atom?lang=" + url.QueryEscape(lang)
	return c.getAtom(ctx, u)
}

// Search searches the Feedbooks catalog for the given query and language.
func (c *Client) Search(ctx context.Context, query, lang string) ([]Book, error) {
	u := c.cfg.BaseURL + "/search.atom?query=" + url.QueryEscape(query) + "&lang=" + url.QueryEscape(lang)
	return c.getAtom(ctx, u)
}

// Featured returns the featured books feed.
func (c *Client) Featured(ctx context.Context) ([]Book, error) {
	u := c.cfg.BaseURL + "/featured.atom"
	return c.getAtom(ctx, u)
}

// getAtom fetches a URL and decodes the Atom feed into a slice of Books.
func (c *Client) getAtom(ctx context.Context, rawURL string) ([]Book, error) {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var feed atomFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("decode %s: %w", rawURL, err)
	}
	books := make([]Book, 0, len(feed.Entries))
	for _, e := range feed.Entries {
		books = append(books, entryToBook(e))
	}
	return books, nil
}

// get fetches a URL with pacing and retries.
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
	req.Header.Set("Accept", "application/atom+xml, application/xml")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, false, ErrNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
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
