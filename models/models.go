package models

import "time"

// Article represents a news article
type Article struct {
	ID              string    `json:"id" db:"id"`
	Title           string    `json:"title" db:"title"`
	Description     string    `json:"description" db:"description"`
	URL             string    `json:"url" db:"url"`
	PublicationDate time.Time `json:"publication_date" db:"publication_date"`
	SourceName      string    `json:"source_name" db:"source_name"`
	Category        []string  `json:"category" db:"category"`
	RelevanceScore  float64   `json:"relevance_score" db:"relevance_score"`
	Latitude        float64   `json:"latitude" db:"latitude"`
	Longitude       float64   `json:"longitude" db:"longitude"`
	TrendingScore   float64   `json:"trending_score" db:"trending_score"`
}

// EnrichedArticle includes LLM-generated summary
type EnrichedArticle struct {
	Article
	LLMSummary string   `json:"llm_summary"`
	Distance   *float64 `json:"distance,omitempty"` // For nearby queries
}

type Entity struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// QueryIntent represents the processed user query
type QueryIntent struct {
	Entities       []Entity `json:"entities"`
	Intent         string   `json:"intent"` // enum-> category, score, search, source, nearby
	Category       string   `json:"category,omitempty"`
	SourceName     string   `json:"source_name,omitempty"`
	SearchQuery    string   `json:"search_query,omitempty"`
	Latitude       *float64 `json:"latitude,omitempty"`
	Longitude      *float64 `json:"longitude,omitempty"`
	Radius         float64  `json:"radius,omitempty"`
	ScoreThreshold float64  `json:"score_threshold,omitempty"`
}

// APIResponse represents the final API response
type APIResponse struct {
	Articles []EnrichedArticle `json:"articles"`
	Total    int               `json:"total"`
	Query    string            `json:"query,omitempty"`
}

// UserEvent represents user interaction with articles
type UserEvent struct {
	UserID    string    `json:"user_id" db:"user_id"`
	ArticleID string    `json:"article_id" db:"article_id"`
	EventType string    `json:"event_type" db:"event_type"` // view, click
	Latitude  float64   `json:"latitude" db:"latitude"`
	Longitude float64   `json:"longitude" db:"longitude"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
}

// TrendingArticle represents an article with trending score
type TrendingArticle struct {
	EnrichedArticle
	TrendingScore float64 `json:"trending_score"`
}

type OllamaRequest struct {
	Model    string          `json:"model"`
	Messages []OllamaMessage `json:"messages"`
	Format   string          `json:"format,omitempty"`
	Stream   bool            `json:"stream"`
}

type OllamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
