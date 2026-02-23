package service

import (
	"context"
	"fmt"
	"news-retrieval-system/llm"
	"news-retrieval-system/models"
	"news-retrieval-system/repository"
)

type NewsService struct {
	repo       *repository.ArticleRepository
	llmService *llm.LLMService
}

func NewNewsService(repo *repository.ArticleRepository, llmService *llm.LLMService) *NewsService {
	return &NewsService{
		repo:       repo,
		llmService: llmService,
	}
}

// GetNews retrieves and enriches news articles based on query intent
func (s *NewsService) GetNews(ctx context.Context, query string, userLat, userLon *float64, limit int) (*models.APIResponse, error) {
	// Processing user query with LLM to extract intent
	intent, err := s.llmService.AnalyzeUserQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to process query: %w", err)
	}

	// Retrieve articles based on intent
	articles, err := s.retrieveArticles(intent, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve articles: %w", err)
	}

	if len(articles) == 0 {
		return &models.APIResponse{
			Articles: []models.EnrichedArticle{},
			Total:    0,
			Query:    query,
		}, nil
	}

	// Enrich articles with LLM summaries
	enrichedArticles, err := s.enrichArticles(ctx, articles)
	if err != nil {
		return nil, fmt.Errorf("failed to enrich articles: %w", err)
	}

	return &models.APIResponse{
		Articles: enrichedArticles,
		Total:    len(enrichedArticles),
		Query:    query,
	}, nil
}

// GetNewsByIntent retrieves articles when intent is directly provided
func (s *NewsService) GetNewsByIntent(ctx context.Context, intent *models.QueryIntent, limit int) (*models.APIResponse, error) {
	articles, err := s.retrieveArticles(intent, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve articles: %w", err)
	}

	if len(articles) == 0 {
		return &models.APIResponse{
			Articles: []models.EnrichedArticle{},
			Total:    0,
		}, nil
	}

	enrichedArticles, err := s.enrichArticles(ctx, articles)
	if err != nil {
		return nil, fmt.Errorf("failed to enrich articles: %w", err)
	}
	return &models.APIResponse{
		Articles: enrichedArticles,
		Total:    len(enrichedArticles),
	}, nil
}

// retrieveArticles fetches articles based on the query intent
func (s *NewsService) retrieveArticles(intent *models.QueryIntent, limit int) ([]models.Article, error) {
	switch intent.Intent {
	case "category":
		if intent.Category == "" {
			return nil, fmt.Errorf("category not specified")
		}
		return s.repo.GetByCategory(intent.Category, limit)

	case "source":
		if intent.SourceName == "" {
			return nil, fmt.Errorf("source not specified")
		}
		return s.repo.GetBySource(intent.SourceName, limit)

	case "score":
		threshold := intent.ScoreThreshold
		if threshold == 0 {
			threshold = 0.7 // Default threshold
		}
		return s.repo.GetByScore(threshold, limit)

	case "search":
		if intent.SearchQuery == "" {
			return nil, fmt.Errorf("search query not specified")
		}
		return s.repo.SearchArticles(intent.SearchQuery, limit)

	case "nearby":
		if intent.Latitude == nil || intent.Longitude == nil {
			return nil, fmt.Errorf("location not specified for nearby search")
		}
		radius := intent.Radius
		if radius == 0 {
			radius = 10.0 // Default 10km
		}
		return s.repo.GetNearby(*intent.Latitude, *intent.Longitude, radius, limit)

	default:
		// Default to search with all entities
		searchQuery := intent.SearchQuery
		if searchQuery == "" && len(intent.Entities) > 0 {
			searchQuery = intent.Entities[0].Name
		}
		if searchQuery == "" {
			return nil, fmt.Errorf("unable to determine search strategy")
		}
		return s.repo.SearchArticles(searchQuery, limit)
	}
}

// enrichArticles adds LLM-generated summaries to articles
func (s *NewsService) enrichArticles(ctx context.Context, articles []models.Article) ([]models.EnrichedArticle, error) {
	summaries, err := s.llmService.GenerateSummaries(ctx, articles)
	if err != nil {
		return nil, err
	}

	enrichedArticles := make([]models.EnrichedArticle, len(articles))
	for i, article := range articles {
		enrichedArticles[i] = models.EnrichedArticle{
			Article:    article,
			LLMSummary: summaries[i],
		}
	}

	return enrichedArticles, nil
}

// GetTrendingNews retrieves trending articles based on user engagement
func (s *NewsService) GetTrendingNews(ctx context.Context, lat, lon, radiusKm float64, limit int) (*models.APIResponse, error) {
	articles, err := s.repo.GetTrendingByLocation(lat, lon, radiusKm, limit, 24) //defgault value == 24 hours
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve trending articles: %w", err)
	}

	if len(articles) == 0 {
		return &models.APIResponse{
			Articles: []models.EnrichedArticle{},
			Total:    0,
		}, nil
	}

	enrichedArticles, err := s.enrichArticles(ctx, articles)
	if err != nil {
		return nil, fmt.Errorf("failed to enrich articles: %w", err)
	}

	return &models.APIResponse{
		Articles: enrichedArticles,
		Total:    len(enrichedArticles),
	}, nil
}

// RecordUserEvent records user interaction with an article
func (s *NewsService) RecordUserEvent(event models.UserEvent) error {
	return s.repo.InsertUserEvent(event)
}
