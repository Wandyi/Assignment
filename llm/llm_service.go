package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"news-retrieval-system/models"
	"strings"

	ollama "github.com/ollama/ollama/api"
	openai "github.com/sashabaranov/go-openai"
)

type LLMService struct {
	openAIClient *openai.Client
	ollamaClient *ollama.Client
}

func NewLLMService(apiKey string) *LLMService {
	client, err := ollama.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}
	return &LLMService{
		ollamaClient: client,
	}
}

// GenerateSummary creates a concise summary of an article
func (s *LLMService) GenerateSummary(ctx context.Context, title, description string) (string, error) {
	prompt := fmt.Sprintf("Summarize this news article in 1-2 concise sentences:\n\nTitle: %s\nDescription: %s", title, description)

	req := &ollama.ChatRequest{
		Model:  "qwen3:8b",
		Format: json.RawMessage{},
		Messages: []ollama.Message{
			{Role: "system", Content: prompt},
		},
	}

	var respContent strings.Builder

	err := s.ollamaClient.Chat(ctx, req, func(resp ollama.ChatResponse) error {
		respContent.WriteString(resp.Message.Content)
		return nil
	})
	if err != nil {
		return "", err
	}

	content := cleanJSON(respContent.String())

	return content, nil
}

// GenerateSummaries creates summaries for multiple articles in batch
func (s *LLMService) GenerateSummaries(ctx context.Context, articles []models.Article) ([]string, error) {
	summaries := make([]string, len(articles))

	// Process in batches to avoid rate limits
	for i, article := range articles {
		summary, err := s.GenerateSummary(ctx, article.Title, article.Description)
		if err != nil {
			log.Printf("summary generation failed %w", err)
			// If summary generation fails, use description as fallback
			summaries[i] = truncateString(article.Description, 200)
		} else {
			summaries[i] = summary
		}
	}

	return summaries, nil
}

// Helper function to truncate strings
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func (l *LLMService) AnalyzeUserQuery(ctx context.Context, userQuery string) (*models.QueryIntent, error) {

	systemPrompt := `You are an AI assistant that analyzes news search queries. Return only valid JSON. No markdown. No explanations.
		Extract entities (people, organizations, locations, events) and determine the search intent.
						Intent types can be:
						- "category"
						- "source"
						- "score"
						- "search"
						- "nearby"
						
						Return JSON:
						{
						  "entities": [],
						  "intent": "",
						  "category": "",
						  "source_name": "",
						  "search_query": "",
						  "score_threshold": 0.7
						}
						`

	req := &ollama.ChatRequest{
		Model:  "qwen3:8b",
		Format: json.RawMessage{},
		Messages: []ollama.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userQuery},
		},
	}

	var respContent strings.Builder

	err := l.ollamaClient.Chat(ctx, req, func(resp ollama.ChatResponse) error {
		respContent.WriteString(resp.Message.Content)
		return nil
	})
	if err != nil {
		return nil, err
	}

	content := cleanJSON(respContent.String())

	var parsed models.QueryIntent
	if err = json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, err
	}

	return &parsed, nil
}

func cleanJSON(input string) string {
	start := strings.Index(input, "{")
	end := strings.LastIndex(input, "}")
	if start == -1 || end == -1 {
		return input
	}
	return input[start : end+1]
}
