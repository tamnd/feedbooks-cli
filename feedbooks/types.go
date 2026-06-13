package feedbooks

import (
	"strconv"
	"strings"
)

// Book is the data record emitted for every ebook entry.
type Book struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Summary     string `json:"summary"`
	Language    string `json:"language"`
	Publisher   string `json:"publisher"`
	Genre       string `json:"genre"`
	Updated     string `json:"updated"`
	DownloadURL string `json:"download_url"`
	CoverURL    string `json:"cover_url"`
	PageURL     string `json:"page_url"`
}

// atomFeed is the top-level Atom feed decoded from XML.
type atomFeed struct {
	Entries []atomEntry `xml:"entry"`
}

// atomEntry is one Atom entry decoded from an OPDS feed.
type atomEntry struct {
	ID      string `xml:"id"`
	Title   string `xml:"title"`
	Updated string `xml:"updated"`
	Summary string `xml:"summary"`
	Content string `xml:"content"`
	Authors []struct {
		Name string `xml:"name"`
	} `xml:"author"`
	Links []struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
		Type string `xml:"type,attr"`
	} `xml:"link"`
	Categories []struct {
		Term  string `xml:"term,attr"`
		Label string `xml:"label,attr"`
	} `xml:"category"`
	// Dublin Core: namespace prefix dc: maps to http://purl.org/dc/elements/1.1/
	Language  string `xml:"http://purl.org/dc/elements/1.1/ language"`
	Publisher string `xml:"http://purl.org/dc/elements/1.1/ publisher"`
}

// entryToBook converts an atomEntry to an exported Book record.
func entryToBook(e atomEntry) Book {
	summary := strings.TrimSpace(e.Summary)
	if summary == "" {
		summary = strings.TrimSpace(e.Content)
	}

	b := Book{
		ID:        extractID(e.ID),
		Title:     strings.TrimSpace(e.Title),
		Summary:   summary,
		Language:  strings.TrimSpace(e.Language),
		Publisher: strings.TrimSpace(e.Publisher),
		Updated:   e.Updated,
	}

	// Author: first <author><name>
	if len(e.Authors) > 0 {
		b.Author = strings.TrimSpace(e.Authors[0].Name)
	}

	// Genre: first category with a label; fall back to term
	for _, cat := range e.Categories {
		if cat.Label != "" {
			b.Genre = cat.Label
			break
		}
		if cat.Term != "" {
			b.Genre = cat.Term
		}
	}

	// Links
	for _, lk := range e.Links {
		switch lk.Rel {
		case "http://opds-spec.org/acquisition":
			if b.DownloadURL == "" {
				b.DownloadURL = lk.Href
			}
		case "http://opds-spec.org/image":
			if b.CoverURL == "" {
				b.CoverURL = lk.Href
			}
		case "alternate":
			if b.PageURL == "" {
				b.PageURL = lk.Href
			}
		}
	}

	// Fallback page URL from numeric ID
	if b.PageURL == "" && b.ID > 0 {
		b.PageURL = "https://www.feedbooks.com/book/" + strconv.Itoa(b.ID)
	}

	return b
}

// extractID parses the numeric book ID from a Feedbooks book URL.
// e.g. "https://www.feedbooks.com/book/123" → 123
func extractID(rawURL string) int {
	parts := strings.Split(strings.TrimRight(rawURL, "/"), "/")
	if len(parts) == 0 {
		return 0
	}
	id, _ := strconv.Atoi(parts[len(parts)-1])
	return id
}
