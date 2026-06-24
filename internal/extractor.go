package internal

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/go-shiori/go-readability"
)

// ExtractedArticle holds the parsed article content
type ExtractedArticle struct {
	Title   string
	Content string
	URL     string
}

// ExtractArticle fetches a URL and extracts the main article text
func ExtractArticle(rawURL string) (*ExtractedArticle, error) {
	// Validate URL
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("invalid URL: must start with http:// or https://")
	}

	// Fetch the page
	client := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NITE/1.0; news-classifier)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d when fetching article", resp.StatusCode)
	}

	// Parse with go-readability
	parsedURL, _ := url.Parse(rawURL)
	article, err := readability.FromReader(resp.Body, parsedURL)
	if err != nil {
		return nil, fmt.Errorf("extraction failed: %w", err)
	}

	content := strings.TrimSpace(article.TextContent)
	if content == "" {
		return nil, fmt.Errorf("extraction failed: no text content found")
	}

	wordCount := countWords(content)
	if wordCount < 50 {
		return nil, fmt.Errorf("article too short (%d words): may be a login wall or paywall", wordCount)
	}

	// Truncate if needed
	content = truncateArticle(content, 2000, 500)

	title := strings.TrimSpace(article.Title)
	if title == "" {
		title = "Untitled Article"
	}

	return &ExtractedArticle{
		Title:   title,
		Content: content,
		URL:     rawURL,
	}, nil
}

// truncateArticle keeps first N words + last M words if article is too long
func truncateArticle(text string, firstWords, lastWords int) string {
	words := strings.Fields(text)
	total := len(words)
	threshold := firstWords + lastWords + 100 // buffer before we truncate

	if total <= threshold {
		return text
	}

	first := strings.Join(words[:firstWords], " ")
	last := strings.Join(words[total-lastWords:], " ")
	return first + "\n\n[... middle section omitted for length ...]\n\n" + last
}

// countWords counts space-separated words
func countWords(text string) int {
	n := 0
	inWord := false
	for _, r := range text {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			inWord = true
			n++
		}
	}
	return n
}
