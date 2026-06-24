package internal

// Taxonomy constants
var ValidThemes = map[string]bool{
	"Politics":         true,
	"Economy":          true,
	"Technology":       true,
	"Science":          true,
	"Health":           true,
	"Environment":      true,
	"Society":          true,
	"Culture":          true,
	"Sports":           true,
	"Security":         true,
	"Law":              true,
	"Education":        true,
	"Energy":           true,
	"Infrastructure":   true,
	"International":    true,
	"Business":         true,
	"Finance":          true,
	"Labor":            true,
	"Human Rights":     true,
	"Religion":         true,
}

var ValidGenres = map[string]bool{
	"Breaking News":      true,
	"Investigative":      true,
	"Analysis":           true,
	"Opinion":            true,
	"Feature":            true,
	"Profile":            true,
	"Interview":          true,
	"Report":             true,
	"Review":             true,
	"Press Release":      true,
	"Explainer":          true,
	"Live Blog":          true,
	"Data Journalism":    true,
	"Satire":             true,
}

var ValidEventTypes = map[string]bool{
	"Election":           true,
	"Legislation":        true,
	"Court Ruling":       true,
	"Policy Announcement": true,
	"Protest":            true,
	"Conflict":           true,
	"Disaster":           true,
	"Accident":           true,
	"Discovery":          true,
	"Launch":             true,
	"Merger":             true,
	"Resignation":        true,
	"Appointment":        true,
	"Summit":             true,
	"Agreement":          true,
	"Scandal":            true,
	"Award":              true,
	"Death":              true,
	"Birth":              true,
	"Economic Indicator": true,
	"Corporate Earnings": true,
	"Market Movement":    true,
	"Crime":              true,
	"Arrest":             true,
	"Trial":              true,
	"Investigation":      true,
	"Other":              true,
}

var ValidOutcomes = map[string]bool{
	"Positive":    true,
	"Negative":    true,
	"Neutral":     true,
	"Mixed":       true,
	"Uncertain":   true,
}

var ValidStakeholderTypes = map[string]bool{
	"Government":      true,
	"Corporation":     true,
	"NGO":             true,
	"Individual":      true,
	"Political Party": true,
	"Military":        true,
	"Media":           true,
	"Academic":        true,
	"Religious":       true,
	"Community":       true,
	"International":   true,
	"Other":           true,
}

// Stakeholder represents an actor in the article
type Stakeholder struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Role string `json:"role"`
}

// Geography represents a location mentioned in the article
type Geography struct {
	Country string `json:"country,omitempty"`
	Region  string `json:"region,omitempty"`
	City    string `json:"city,omitempty"`
}

// ClassificationResult is the full taxonomy output
type ClassificationResult struct {
	Title        string        `json:"title"`
	Summary      string        `json:"summary"`
	Themes       []string      `json:"themes"`
	Genre        string        `json:"genre"`
	EventType    string        `json:"event_type"`
	Stakeholders []Stakeholder `json:"stakeholders"`
	Geography    []Geography   `json:"geography"`
	Outcomes     []string      `json:"outcomes"`
	Confidence   float64       `json:"confidence"`
	PublishedAt  string        `json:"published_at,omitempty"`
}

// APIResponse is what we return to the frontend
type APIResponse struct {
	Success        bool                  `json:"success"`
	Classification *ClassificationResult `json:"classification,omitempty"`
	ArticleTitle   string                `json:"article_title,omitempty"`
	Error          string                `json:"error,omitempty"`
}

// ClassifyRequest is what the frontend sends
type ClassifyRequest struct {
	URL string `json:"url"`
}
