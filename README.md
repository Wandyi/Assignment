# Contextual News Data Retrieval System

A sophisticated backend system that fetches, organizes, and enriches news articles using LLM-powered query understanding and contextual retrieval.

## Features

### Core Features
- **LLM-Powered Query Processing**: Uses Ollama models to understand user intent and extract entities
- **Multiple Retrieval Strategies**: Category, source, relevance score, text search, and location-based
- **Article Enrichment**: Automatic summarization using LLM
- **Geospatial Queries**: Find news near specific locations using Haversine formula
- **RESTful API**: Clean, versioned API design

### Bonus Features
- **Trending News Feed**: Location-based trending articles computed from user engagement
- **User Event Tracking**: Records views and clicks for trending calculation
- **Caching Support**: Redis integration for performance optimization

## Architecture

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────────────────────────────┐
│          API Layer (Gin)            │
│  - Search, Category, Source, etc.   │
└──────────────┬──────────────────────┘
               │
               ▼
┌──────────────────────────────────────┐
│       Service Layer                  │
│  - Business Logic                    │
│  - Article Enrichment                │
└───────┬──────────────────┬───────────┘
        │                  │
        ▼                  ▼
┌──────────────┐   ┌──────────────────┐
│ LLM Service  │   │   Repository     │
│  (Ollama)    │   │   (PostgreSQL)   │
└──────────────┘   └──────────────────┘
```

## Ranking Algorithms

- **Category/Source**: By publication date (most recent first)
- **Score**: By relevance_score (highest first)
- **Search**: By text matching score + relevance_score
- **Nearby**: By distance from user location (closest first)
- **Trending**: By weighted engagement score (clicks > views) with time decay

## Performance Optimization

- **Database Indexing**: Multi-column indexes on frequently queried fields
- **Full-Text Search**: PostgreSQL GIN indexes for text search
- **Geospatial Indexing**: Optimized for location-based queries
- **Connection Pooling**: Efficient database connection management
- **Caching**: Redis support for trending feeds

