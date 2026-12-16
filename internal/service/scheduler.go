package service

import (
	"context"
	"fmt"
	"log"
	"news-hub/internal/broker"
	"news-hub/internal/domain"
	"time"
)

type SourceProvider interface {
	GetAllSources(ctx context.Context) ([]domain.Source, error)
}

type FeedScheduler struct {
	SourceProvider  SourceProvider
	TaskPublisher   TaskPublisher
	RequestInterval time.Duration
}

func NewFeedScheduler(sp SourceProvider, tp TaskPublisher, interval time.Duration) *FeedScheduler {
	return &FeedScheduler{
		SourceProvider:  sp,
		TaskPublisher:   tp,
		RequestInterval: interval,
	}
}

func (s *FeedScheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.RequestInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Планировщик остановлен")
			return
		case <-ticker.C:
			err := s.enqueueAll(ctx)
			if err != nil {
				log.Printf("failed to enqueue tasks: %v", err)
			}

		}
	}
}

func (s *FeedScheduler) enqueueAll(ctx context.Context) error {
	sources, err := s.SourceProvider.GetAllSources(ctx)
	if err != nil {
		return fmt.Errorf("get all sources: %w", err)
	}
	for _, source := range sources {
		task := broker.FetchTask{
			SourceID: source.ID,
			FeedURL:  source.FeedURL,
		}
		err = s.TaskPublisher.Publish(ctx, task)
		if err != nil {
			log.Printf("failed to publish fetch task for source %d: %v", source.ID, err)
		}
	}
	log.Printf("sent %d sources", len(sources))
	return err
}
