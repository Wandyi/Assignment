package loader

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"news-retrieval-system/models"
	"news-retrieval-system/repository"
	"path/filepath"
	"time"
)

type DataLoader struct {
	repo *repository.ArticleRepository
}

func NewDataLoader(repo *repository.ArticleRepository) *DataLoader {
	return &DataLoader{repo: repo}
}

// ArticleJSON represents the JSON structure from the news_data file
type ArticleJSON struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	URL             string   `json:"url"`
	PublicationDate string   `json:"publication_date"`
	SourceName      string   `json:"source_name"`
	Category        []string `json:"category"`
	RelevanceScore  float64  `json:"relevance_score"`
	Latitude        float64  `json:"latitude"`
	Longitude       float64  `json:"longitude"`
}

// LoadFromFile loads articles from a JSON file
func (l *DataLoader) LoadFromFile(filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var articlesJSON []ArticleJSON
	if err := json.Unmarshal(data, &articlesJSON); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	articles := make([]models.Article, 0, len(articlesJSON))
	for _, aj := range articlesJSON {
		// Parse publication date
		pubDate, err := time.Parse("2006-01-02T15:04:05", aj.PublicationDate)
		if err != nil {
			// Try alternative format
			pubDate, err = time.Parse(time.RFC3339, aj.PublicationDate)
			if err != nil {
				fmt.Printf("Warning: failed to parse date for article %s: %v\n", aj.ID, err)
				pubDate = time.Now()
			}
		}

		article := models.Article{
			ID:              aj.ID,
			Title:           aj.Title,
			Description:     aj.Description,
			URL:             aj.URL,
			PublicationDate: pubDate,
			SourceName:      aj.SourceName,
			Category:        aj.Category,
			RelevanceScore:  aj.RelevanceScore,
			Latitude:        aj.Latitude,
			Longitude:       aj.Longitude,
		}
		articles = append(articles, article)
	}

	if err := l.repo.InsertArticles(articles); err != nil {
		return fmt.Errorf("failed to insert articles: %w", err)
	}

	fmt.Printf("Successfully loaded %d articles from %s\n", len(articles), filePath)
	return nil
}

// LoadFromDirectory loads all JSON files from a directory
func (l *DataLoader) LoadFromDirectory(dirPath string) error {
	files, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	totalLoaded := 0
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".json" {
			filePath := filepath.Join(dirPath, file.Name())
			if err := l.LoadFromFile(filePath); err != nil {
				fmt.Printf("Warning: failed to load %s: %v\n", filePath, err)
				continue
			}
			totalLoaded++
		}
	}

	if totalLoaded == 0 {
		return fmt.Errorf("no JSON files found in directory")
	}

	fmt.Printf("Successfully loaded data from %d files\n", totalLoaded)
	return nil
}
