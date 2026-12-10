package domain

import "time"

type Source struct {
	ID            int64      `json:"id"`
	TabID         int64      `json:"tab_id"`
	Name          string     `json:"name"`
	FeedURL       string     `json:"feed_url"`
	LastFetchedAt *time.Time `json:"last_fetched_at"`
}
