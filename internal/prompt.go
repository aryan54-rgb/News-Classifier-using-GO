package internal

import (
	"fmt"
	"strings"
)

// BuildClassificationPrompt constructs the LLM prompt for taxonomy classification
func BuildClassificationPrompt(article *ExtractedArticle) string {
	themeList := keys(ValidThemes)
	genreList := keys(ValidGenres)
	eventTypeList := keys(ValidEventTypes)
	outcomeList := keys(ValidOutcomes)
	stakeholderTypeList := keys(ValidStakeholderTypes)

	return fmt.Sprintf(`You are a news taxonomy classifier. Analyze the provided news article and return a structured JSON classification.

ARTICLE URL: %s
ARTICLE TITLE: %s

ARTICLE TEXT:
---
%s
---

CLASSIFICATION TASK:
Analyze the article and return ONLY a valid JSON object with this exact structure:

{
  "title": "the article's title or a short descriptive title",
  "summary": "2-3 sentence summary of the article",
  "themes": ["array of applicable themes from the allowed list"],
  "genre": "single genre from the allowed list",
  "event_type": "single event type from the allowed list",
  "stakeholders": [
    {
      "name": "entity name",
      "type": "stakeholder type from allowed list",
      "role": "brief role description (subject/actor/affected/mentioned)"
    }
  ],
  "geography": [
    {
      "country": "country name or empty string",
      "region": "state/province/region or empty string",
      "city": "city name or empty string"
    }
  ],
  "outcomes": ["array of outcome values from the allowed list"],
  "confidence": 0.85,
  "published_at": "ISO date if determinable, otherwise empty string"
}

ALLOWED VALUES:

themes (pick 1-4 that apply):
%s

genre (pick exactly one):
%s

event_type (pick exactly one):
%s

outcomes (pick 1-2 that apply):
%s

stakeholder types (for each stakeholder):
%s

RULES:
1. Return ONLY the JSON object. No markdown, no explanation, no code fences.
2. Every field is required.
3. Use only values from the allowed lists.
4. themes and outcomes must be arrays even if only one item.
5. stakeholders should include the 2-5 most important actors.
6. geography should include all significant locations mentioned.
7. confidence is a float between 0.0 and 1.0 reflecting your certainty.
8. If you cannot determine a value, use the closest match or "Other".`,
		article.URL,
		article.Title,
		article.Content,
		formatList(themeList),
		formatList(genreList),
		formatList(eventTypeList),
		formatList(outcomeList),
		formatList(stakeholderTypeList),
	)
}

func keys(m map[string]bool) []string {
	result := make([]string, 0, len(m))
	for k := range m {
		result = append(result, k)
	}
	return result
}

func formatList(items []string) string {
	quoted := make([]string, len(items))
	for i, v := range items {
		quoted[i] = fmt.Sprintf("  - %s", v)
	}
	return strings.Join(quoted, "\n")
}
