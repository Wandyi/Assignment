package main

import (
	"log"
	"news-retrieval-system/config"
	"news-retrieval-system/database"
	"news-retrieval-system/handlers"
	"news-retrieval-system/llm"
	"news-retrieval-system/loader"
	"news-retrieval-system/repository"
	"news-retrieval-system/service"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize schema
	if err := db.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	// Initialize repository
	articleRepo := repository.NewArticleRepository(db.DB)

	// Load data from file if provided
	if dataPath := os.Getenv("DATA_PATH"); dataPath != "" {
		dataLoader := loader.NewDataLoader(articleRepo)
		if err := dataLoader.LoadFromFile(dataPath); err != nil {
			log.Printf("Warning: Failed to load data: %v", err)
		}
	}

	// Initialize LLM service
	llmService := llm.NewLLMService(cfg.LLMApiKey)

	// Initialize service layer
	newsService := service.NewNewsService(articleRepo, llmService)

	// Initialize handlers
	newsHandler := handlers.NewNewsHandler(newsService)

	// Setup router
	router := setupRouter(newsHandler)

	// Start server
	log.Printf("Starting server on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRouter(h *handlers.NewsHandler) *gin.Engine {
	router := gin.Default()

	// Health check
	router.GET("/health", h.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		news := v1.Group("/news")
		{
			// Main search endpoint with LLM processing
			news.GET("/search", h.SearchNews)

			// Specific endpoint types
			news.GET("/category", h.GetByCategory)
			news.GET("/source", h.GetBySource)
			news.GET("/score", h.GetByScore)
			news.GET("/nearby", h.GetNearby)

			// Bonus: Trending endpoint
			news.GET("/trending", h.GetTrending)

			// Event recording
			news.POST("/event", h.RecordEvent)
		}
	}

	return router
}
