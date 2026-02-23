package repository

import (
	"database/sql"
	"fmt"
	"news-retrieval-system/models"

	"github.com/lib/pq"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// InsertArticles inserts multiple articles from the news_data file
func (r *ArticleRepository) InsertArticles(articles []models.Article) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO articles (id, title, description, url, publication_date, source_name, category, relevance_score, latitude, longitude)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			url = EXCLUDED.url,
			publication_date = EXCLUDED.publication_date,
			source_name = EXCLUDED.source_name,
			category = EXCLUDED.category,
			relevance_score = EXCLUDED.relevance_score,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, article := range articles {
		_, err = stmt.Exec(
			article.ID,
			article.Title,
			article.Description,
			article.URL,
			article.PublicationDate,
			article.SourceName,
			pq.Array(article.Category),
			article.RelevanceScore,
			article.Latitude,
			article.Longitude,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetByCategory retrieves articles by category
func (r *ArticleRepository) GetByCategory(category string, limit int) ([]models.Article, error) {
	query := `
		SELECT id, title, description, url, publication_date, source_name, category, relevance_score, latitude, longitude
		FROM articles
		WHERE $1 = ANY(category)
		ORDER BY publication_date DESC
		LIMIT $2
	`
	return r.queryArticles(query, category, limit)
}

// GetBySource retrieves articles by source
func (r *ArticleRepository) GetBySource(source string, limit int) ([]models.Article, error) {
	query := `
		SELECT id, title, description, url, publication_date, source_name, category, relevance_score, latitude, longitude
		FROM articles
		WHERE source_name ILIKE $1
		ORDER BY publication_date DESC
		LIMIT $2
	`
	return r.queryArticles(query, "%"+source+"%", limit)
}

// GetByScore retrieves articles with score above threshold
func (r *ArticleRepository) GetByScore(threshold float64, limit int) ([]models.Article, error) {
	query := `
		SELECT id, title, description, url, publication_date, source_name, category, relevance_score, latitude, longitude
		FROM articles
		WHERE relevance_score >= $1
		ORDER BY relevance_score DESC
		LIMIT $2
	`
	return r.queryArticles(query, threshold, limit)
}

// SearchArticles performs full-text search on title and description
func (r *ArticleRepository) SearchArticles(searchQuery string, limit int) ([]models.Article, error) {
	query := `
		SELECT id, title, description, url, publication_date, source_name, category, relevance_score, latitude, longitude,
		       ts_rank(to_tsvector('english', title || ' ' || description), plainto_tsquery('english', $1)) as rank
		FROM articles
		WHERE to_tsvector('english', title || ' ' || description) @@ plainto_tsquery('english', $1)
		ORDER BY rank DESC, relevance_score DESC
		LIMIT $2
	`

	rows, err := r.db.Query(query, searchQuery, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var article models.Article
		var rank float64
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Description,
			&article.URL,
			&article.PublicationDate,
			&article.SourceName,
			pq.Array(&article.Category),
			&article.RelevanceScore,
			&article.Latitude,
			&article.Longitude,
			&rank,
		)
		if err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	return articles, rows.Err()
}

// GetNearby retrieves articles within radius (in km) of given location
func (r *ArticleRepository) GetNearby(lat, lon, radiusKm float64, limit int) ([]models.Article, error) {
	// Using Haversine formula in SQL
	query := `
		SELECT id, title, description, url, publication_date, source_name, category, relevance_score, latitude, longitude,
		       (6371 * acos(cos(radians($1)) * cos(radians(latitude)) * cos(radians(longitude) - radians($2)) + sin(radians($1)) * sin(radians(latitude)))) AS distance
		FROM articles
		WHERE (6371 * acos(cos(radians($1)) * cos(radians(latitude)) * cos(radians(longitude) - radians($2)) + sin(radians($1)) * sin(radians(latitude)))) <= $3
		ORDER BY distance ASC
		LIMIT $4
	`

	rows, err := r.db.Query(query, lat, lon, radiusKm, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var article models.Article
		var distance float64
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Description,
			&article.URL,
			&article.PublicationDate,
			&article.SourceName,
			pq.Array(&article.Category),
			&article.RelevanceScore,
			&article.Latitude,
			&article.Longitude,
			&distance,
		)
		if err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	return articles, rows.Err()
}

// GetTrendingByLocation retrieves trending articles based on user events
func (r *ArticleRepository) GetTrendingByLocation(lat, lon, radiusKm float64, limit, interval int) ([]models.Article, error) {
	query := `
		WITH recent_events AS (
			SELECT 
				article_id,
				COUNT(*) as event_count,
				SUM(CASE WHEN event_type = 'click' THEN 2 ELSE 1 END) as weighted_count,
				MAX(timestamp) as last_event
			FROM user_events
			WHERE timestamp > NOW() - INTERVAL '%d hours'
			AND (6371 * acos(cos(radians($1)) * cos(radians(latitude)) * cos(radians(longitude) - radians($2)) + sin(radians($1)) * sin(radians(latitude)))) <= $3
			GROUP BY article_id
		)
		SELECT 
			a.id, a.title, a.description, a.url, a.publication_date, a.source_name, 
			a.category, a.relevance_score, a.latitude, a.longitude,
			re.weighted_count * (1 + 1.0 / EXTRACT(EPOCH FROM (NOW() - re.last_event)) / 3600) as trending_score
		FROM articles a
		JOIN recent_events re ON a.id = re.article_id
		ORDER BY trending_score DESC
		LIMIT $4
	`

	query = fmt.Sprintf(query, interval)
	return r.queryArticlesByTrendingScore(query, lat, lon, radiusKm, limit)
}

// Helper function to execute queries and scan results
func (r *ArticleRepository) queryArticles(query string, args ...interface{}) ([]models.Article, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var article models.Article
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Description,
			&article.URL,
			&article.PublicationDate,
			&article.SourceName,
			pq.Array(&article.Category),
			&article.RelevanceScore,
			&article.Latitude,
			&article.Longitude,
		)
		if err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	return articles, rows.Err()
}

// InsertUserEvent records user interaction
func (r *ArticleRepository) InsertUserEvent(event models.UserEvent) error {
	query := `
		INSERT INTO user_events (user_id, article_id, event_type, latitude, longitude, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(query, event.UserID, event.ArticleID, event.EventType, event.Latitude, event.Longitude, event.Timestamp)
	return err
}

func (r *ArticleRepository) queryArticlesByTrendingScore(query string, args ...interface{}) ([]models.Article, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var article models.Article
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Description,
			&article.URL,
			&article.PublicationDate,
			&article.SourceName,
			pq.Array(&article.Category),
			&article.RelevanceScore,
			&article.Latitude,
			&article.Longitude,
			&article.TrendingScore,
		)
		if err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	return articles, rows.Err()
}
