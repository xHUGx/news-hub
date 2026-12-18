package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"news-hub/internal/broker"
	"news-hub/internal/domain"
)

type TaskPublisher interface {
	Publish(ctx context.Context, task broker.FetchTask) error
}

type TabRepository interface {
	CreateTab(ctx context.Context, tab domain.Tab) (domain.Tab, error)
	GetTabsByUserID(ctx context.Context, userID int64) ([]domain.Tab, error)
	GetTabByID(ctx context.Context, userID int64) (domain.Tab, error)
	CreateSource(ctx context.Context, source domain.Source) (domain.Source, error)
	GetSourcesByTabID(ctx context.Context, tabID int64) ([]domain.Source, error)
	DeleteSource(ctx context.Context, sourceID int64) error
	DeleteTab(ctx context.Context, tabID int64) error
	GetSourceByID(ctx context.Context, sourceID int64) (domain.Source, error)
	UpdateSource(ctx context.Context, source domain.Source) (domain.Source, error)
}

type ArticleRepository interface {
	GetByTabID(ctx context.Context, tabID int64, limit int) ([]domain.Article, error)
	GetByID(ctx context.Context, id int64) (domain.Article, error)
}

type ArticleCache interface {
	GetArticle(ctx context.Context, id int64) (domain.Article, bool, error)
	SetArticle(ctx context.Context, article domain.Article) error
}

type NewsService struct {
	tabs      TabRepository
	articles  ArticleRepository
	publisher TaskPublisher
	cache     ArticleCache
}

func NewNewsService(tabs TabRepository, articles ArticleRepository, publisher TaskPublisher, cache ArticleCache) *NewsService {
	return &NewsService{
		tabs:      tabs,
		articles:  articles,
		publisher: publisher,
		cache:     cache,
	}
}

func (s *NewsService) CreateTab(ctx context.Context, userID int64, title string, position int) (domain.Tab, error) {
	if title == "" {
		return domain.Tab{}, errors.New("empty title")
	}
	tab, err := s.tabs.CreateTab(ctx, domain.Tab{
		UserID:   userID,
		Title:    title,
		Position: position,
	})
	if err != nil {
		return domain.Tab{}, fmt.Errorf("create news tab: %w", err)
	}
	return tab, nil
}
func (s *NewsService) DeleteTab(ctx context.Context, userID, tabID int64) error {
	tab, err := s.tabs.GetTabByID(ctx, tabID)
	if err != nil {
		return fmt.Errorf("get news tab: %w", err)
	}
	if tab.UserID != userID {
		return domain.ErrForbidden
	}
	err = s.tabs.DeleteTab(ctx, tabID)
	if err != nil {
		return fmt.Errorf("delete news tab: %w", err)
	}
	return nil
}

func (s *NewsService) GetUserTabs(ctx context.Context, userID int64) ([]domain.Tab, error) {
	tabs, err := s.tabs.GetTabsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get tabs: %w", err)
	}
	return tabs, nil
}

// AddSource Добавляем новый источник и сразу кладем его в брокер сообщений
func (s *NewsService) AddSource(ctx context.Context, userID, tabID int64, name, feedURL string) (domain.Source, error) {
	if name == "" || feedURL == "" {
		return domain.Source{}, fmt.Errorf("name or feed url is empty")
	}
	tab, err := s.tabs.GetTabByID(ctx, tabID)
	if err != nil {
		return domain.Source{}, fmt.Errorf("get tab: %w", err)
	}

	if tab.UserID != userID {
		return domain.Source{}, domain.ErrForbidden
	}

	source, err := s.tabs.CreateSource(ctx, domain.Source{
		TabID:   tabID,
		Name:    name,
		FeedURL: feedURL,
	})
	if err != nil {
		return domain.Source{}, fmt.Errorf("create news source: %w", err)
	}

	task := broker.FetchTask{
		SourceID: source.ID,
		FeedURL:  source.FeedURL,
	}
	err = s.publisher.Publish(ctx, task)
	if err != nil {
		log.Printf("failed to publish fetch task for source %d: %v", source.ID, err)
	}

	return source, nil
}

func (s *NewsService) DeleteSource(ctx context.Context, userID, sourceId int64) error {
	source, err := s.tabs.GetSourceByID(ctx, sourceId)
	if err != nil {
		return fmt.Errorf("get news source: %w", err)
	}
	tab, err := s.tabs.GetTabByID(ctx, source.TabID)
	if err != nil {
		return fmt.Errorf("get source: %w", err)
	}
	if tab.UserID != userID {
		return domain.ErrForbidden
	}
	err = s.tabs.DeleteSource(ctx, sourceId)
	if err != nil {
		return fmt.Errorf("delete news source: %w", err)
	}
	return nil
}

func (s *NewsService) UpdateSource(ctx context.Context, userID, sourceID int64, name, feedURL string) (domain.Source, error) {
	if name == "" || feedURL == "" {
		return domain.Source{}, fmt.Errorf("name or feed url is empty")
	}
	source, err := s.tabs.GetSourceByID(ctx, sourceID)
	if err != nil {
		return domain.Source{}, fmt.Errorf("get news source: %w", err)
	}
	tab, err := s.tabs.GetTabByID(ctx, source.TabID)
	if err != nil {
		return domain.Source{}, fmt.Errorf("get source: %w", err)
	}
	if tab.UserID != userID {
		return domain.Source{}, domain.ErrForbidden
	}
	source.FeedURL = feedURL
	source.Name = name
	updatedSource, err := s.tabs.UpdateSource(ctx, source)
	if err != nil {
		return domain.Source{}, fmt.Errorf("update news source: %w", err)
	}
	return updatedSource, nil
}

func (s *NewsService) GetTabArticles(ctx context.Context, userID, tabID int64) ([]domain.Article, error) {
	tab, err := s.tabs.GetTabByID(ctx, tabID)
	if err != nil {
		return nil, fmt.Errorf("get tab: %w", err)
	}
	if tab.UserID != userID {
		return []domain.Article{}, domain.ErrForbidden
	}
	articles, err := s.articles.GetByTabID(ctx, tabID, 30)
	if err != nil {
		return nil, fmt.Errorf("get articles: %w", err)
	}

	return articles, nil
}

func (s *NewsService) GetTabSources(ctx context.Context, userID, tabID int64) ([]domain.Source, error) {
	tab, err := s.tabs.GetTabByID(ctx, tabID)
	if err != nil {
		return nil, fmt.Errorf("get tab: %w", err)
	}
	if tab.UserID != userID {
		return []domain.Source{}, domain.ErrForbidden
	}
	sources, err := s.tabs.GetSourcesByTabID(ctx, tabID)
	if err != nil {
		return nil, fmt.Errorf("get sources: %w", err)
	}

	return sources, nil
}

func (s *NewsService) GetArticle(ctx context.Context, articleID int64) (domain.Article, error) {
	article, found, err := s.cache.GetArticle(ctx, articleID)
	if err != nil {
		log.Printf("get article from cache: %v", err)
	}
	if found == true {
		log.Printf("CACHE HIT for article: %v", article.Title)
		return article, nil
	}

	article, err = s.articles.GetByID(ctx, articleID)
	if err != nil {
		return domain.Article{}, fmt.Errorf("get article: %w", err)
	}

	err = s.cache.SetArticle(ctx, article)
	if err != nil {
		log.Printf("failed to cache article: %v", err)
	}

	return article, nil
}
