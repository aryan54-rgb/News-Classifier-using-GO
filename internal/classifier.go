package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	openRouterURL    = "https://openrouter.ai/api/v1/chat/completions"
	defaultModel     = "google/gemma-3-27b-it"
	defaultMaxTokens = 2048
)

// openRouterRequest is the request payload
type openRouterRequest struct {
	Model          string          `json:"model"`
	Messages       []orMessage     `json:"messages"`
	Temperature    float64         `json:"temperature"`
	MaxTokens      int             `json:"max_tokens"`
	ResponseFormat *responseFormat `json:"response_format,omitempty"`
}

type orMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type string `json:"type"`
}

// openRouterResponse is the response payload
type openRouterResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error,omitempty"`
}

// Classify sends article to OpenRouter and returns a validated classification
func Classify(article *ExtractedArticle) (*ClassificationResult, error) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY environment variable is not set")
	}

	model := os.Getenv("OPENROUTER_MODEL")

	if model == "" {
		model = defaultModel
	}

	prompt := BuildClassificationPrompt(article)

	payload := openRouterRequest{
		Model: model,
		Messages: []orMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature:    0,
		MaxTokens:      defaultMaxTokens,
		ResponseFormat: &responseFormat{Type: "json_object"},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	client := &http.Client{Timeout: 60 * time.Second}
	req, err := http.NewRequest("POST", openRouterURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/nite-classifier")
	req.Header.Set("X-Title", "NITE News Intelligence Taxonomy Engine")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenRouter request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var orResp openRouterResponse
	if err := json.Unmarshal(respBody, &orResp); err != nil {
		return nil, fmt.Errorf("failed to parse OpenRouter response: %w", err)
	}

	if orResp.Error != nil {
		return nil, fmt.Errorf("OpenRouter API error: %s", orResp.Error.Message)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenRouter returned HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	if len(orResp.Choices) == 0 {
		return nil, fmt.Errorf("OpenRouter returned no choices")
	}

	content := strings.TrimSpace(orResp.Choices[0].Message.Content)
	if content == "" {
		return nil, fmt.Errorf("OpenRouter returned empty content")
	}

	// Strip potential markdown fences
	content = stripMarkdownFences(content)

	// Parse JSON
	var result ClassificationResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("model returned invalid JSON: %w\nRaw: %s", err, truncateStr(content, 300))
	}

	// Validate
	if err := validateClassification(&result); err != nil {
		return nil, fmt.Errorf("classification validation failed: %w", err)
	}

	return &result, nil
}

// validateClassification checks that taxonomy values are within allowed sets
func validateClassification(r *ClassificationResult) error {
	// Validate themes
	for _, t := range r.Themes {
		if !ValidThemes[t] {
			// Try to find a close match, otherwise remove it
			r.Themes = filterValid(r.Themes, ValidThemes)
			break
		}
	}
	if len(r.Themes) == 0 {
		r.Themes = []string{"Society"} // fallback
	}

	// Validate genre
	if !ValidGenres[r.Genre] {
		r.Genre = "Report" // fallback
	}

	// Validate event type
	if !ValidEventTypes[r.EventType] {
		r.EventType = "Other" // fallback
	}

	// Validate outcomes
	for _, o := range r.Outcomes {
		if !ValidOutcomes[o] {
			r.Outcomes = filterValid(r.Outcomes, ValidOutcomes)
			break
		}
	}
	if len(r.Outcomes) == 0 {
		r.Outcomes = []string{"Neutral"} // fallback
	}

	// Validate stakeholder types
	for i := range r.Stakeholders {
		if !ValidStakeholderTypes[r.Stakeholders[i].Type] {
			r.Stakeholders[i].Type = "Other"
		}
	}

	// Clamp confidence
	if r.Confidence < 0 {
		r.Confidence = 0
	}
	if r.Confidence > 1 {
		r.Confidence = 1
	}

	return nil
}

func filterValid(items []string, valid map[string]bool) []string {
	result := []string{}
	for _, v := range items {
		if valid[v] {
			result = append(result, v)
		}
	}
	return result
}

func stripMarkdownFences(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
