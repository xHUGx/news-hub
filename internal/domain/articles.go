package domain

import "time"

type Article struct {
	ID          int64     `json:"id"`
	SourceID    int64     `json:"source_id"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Content     string    `json:"content,omitempty"`
	OriginalURL string    `json:"original_url"`
	PublishedAt time.Time `json:"published_at"`
	IsRead      bool      `json:"is_read"`
}
