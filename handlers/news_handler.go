package handlers

import (
	"context"
	"net/http"
	"news-retrieval-system/models"
	"news-retrieval-system/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type NewsHandler struct {
	newsService *service.NewsService
}

func NewNewsHandler(newsService *service.NewsService) *NewsHandler {
	return &NewsHandler{
		newsService: newsService,
	}
}

// SearchNews handles general news search with LLM processing
// GET /api/v1/news/search?query=...&lat=...&lon=...&limit=5
func (h *NewsHandler) SearchNews(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter is required"})
		return
	}

	var userLat, userLon *float64
	if latStr := c.Query("lat"); latStr != "" {
		lat, err := strconv.ParseFloat(latStr, 64)
		if err == nil {
			userLat = &lat
		}
	}
	if lonStr := c.Query("lon"); lonStr != "" {
		lon, err := strconv.ParseFloat(lonStr, 64)
		if err == nil {
			userLon = &lon
		}
	}

	limit := parseLimit(c.Query("limit"), 5)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	response, err := h.newsService.GetNews(ctx, query, userLat, userLon, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetByCategory handles category-based retrieval
// GET /api/v1/news/category?category=Technology&limit=5
func (h *NewsHandler) GetByCategory(c *gin.Context) {
	category := c.Query("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category parameter is required"})
		return
	}

	limit := parseLimit(c.Query("limit"), 5)

	intent := &models.QueryIntent{
		Intent:   "category",
		Category: category,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	response, err := h.newsService.GetNewsByIntent(ctx, intent, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetBySource handles source-based retrieval
// GET /api/v1/news/source?source=New+York+Times&limit=5
func (h *NewsHandler) GetBySource(c *gin.Context) {
	source := c.Query("source")
	if source == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "source parameter is required"})
		return
	}

	limit := parseLimit(c.Query("limit"), 5)

	intent := &models.QueryIntent{
		Intent:     "source",
		SourceName: source,
	}

	response, err := h.newsService.GetNewsByIntent(c.Request.Context(), intent, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

//GetByScore handles score-based retrieval

func (h *NewsHandler) GetByScore(c *gin.Context) {
	thresholdStr := c.DefaultQuery("threshold", "0.7")
	threshold, err := strconv.ParseFloat(thresholdStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid threshold value"})
		return
	}

	limit := parseLimit(c.Query("limit"), 5)

	intent := &models.QueryIntent{
		Intent:         "score",
		ScoreThreshold: threshold,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	response, err := h.newsService.GetNewsByIntent(ctx, intent, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetNearby handles location-based retrieval
// GET /api/v1/news/nearby?lat=37.4220&lon=-122.0840&radius=10&limit=5
func (h *NewsHandler) GetNearby(c *gin.Context) {
	latStr := c.Query("lat")
	lonStr := c.Query("lon")

	if latStr == "" || lonStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lat and lon parameters are required"})
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid latitude value"})
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid longitude value"})
		return
	}

	radiusStr := c.DefaultQuery("radius", "10")
	radius, err := strconv.ParseFloat(radiusStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid radius value"})
		return
	}

	limit := parseLimit(c.Query("limit"), 5)

	intent := &models.QueryIntent{
		Intent:    "nearby",
		Latitude:  &lat,
		Longitude: &lon,
		Radius:    radius,
	}

	response, err := h.newsService.GetNewsByIntent(c.Request.Context(), intent, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetTrending handles trending news retrieval (BONUS API)
// GET /api/v1/news/trending?lat=37.4220&lon=-122.0840&radius=10&limit=5
func (h *NewsHandler) GetTrending(c *gin.Context) {
	latStr := c.Query("lat")
	lonStr := c.Query("lon")

	if latStr == "" || lonStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lat and lon parameters are required"})
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid latitude value"})
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid longitude value"})
		return
	}

	radiusStr := c.DefaultQuery("radius", "1000")
	radius, err := strconv.ParseFloat(radiusStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid radius value"})
		return
	}

	limit := parseLimit(c.Query("limit"), 5)

	response, err := h.newsService.GetTrendingNews(c.Request.Context(), lat, lon, radius, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// RecordEvent handles user event recording
func (h *NewsHandler) RecordEvent(c *gin.Context) {
	var event models.UserEvent
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	if event.UserID == "" {
		event.UserID = uuid.New().String()
	}

	if err := h.newsService.RecordUserEvent(event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "event recorded successfully"})
}

func (h *NewsHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now(),
	})
}

// Helper function to parse limit parameter
func parseLimit(limitStr string, defaultLimit int) int {
	if limitStr == "" {
		return defaultLimit
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		return defaultLimit
	}
	if limit > 50 {
		return 50 // Max limit
	}
	return limit
}

func (n *NewsHandler) Test(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "test"})
}
