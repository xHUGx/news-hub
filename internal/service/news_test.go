package service_test

import (
	"context"
	"errors"
	"news-hub/internal/broker"
	"news-hub/internal/domain"
	"news-hub/internal/service"
	"reflect"
	"testing"
)

// --- 1. Тестовые двойники (Dummy, Stub, Spy) ---
type dummyPublisher struct{}

func (*dummyPublisher) Publish(ctx context.Context, task broker.FetchTask) error { return nil }

// Stub: отдаёт заранее заданный плейлист
type stubTabRepo struct {
	tab domain.Tab
	err error
}

func (*stubTabRepo) CreateTab(ctx context.Context, tab domain.Tab) (domain.Tab, error) {
	return domain.Tab{}, nil
}

func (*stubTabRepo) GetTabsByUserID(ctx context.Context, userID int64) ([]domain.Tab, error) {
	return []domain.Tab{}, nil
}
func (r *stubTabRepo) GetTabByID(ctx context.Context, tabID int64) (domain.Tab, error) {
	return r.tab, nil
}
func (*stubTabRepo) CreateSource(ctx context.Context, source domain.Source) (domain.Source, error) {
	return domain.Source{}, nil
}
func (*stubTabRepo) GetSourcesByTabID(ctx context.Context, tabID int64) ([]domain.Source, error) {
	return []domain.Source{}, nil
}
func (*stubTabRepo) GetSourceByID(ctx context.Context, sourceID int64) (domain.Source, error) {
	return domain.Source{}, nil
}
func (*stubTabRepo) DeleteTab(ctx context.Context, tabID int64) error {
	return nil
}
func (*stubTabRepo) DeleteSource(ctx context.Context, sourceID int64) error {
	return nil
}
func (*stubTabRepo) UpdateSource(ctx context.Context, source domain.Source) (domain.Source, error) {
	return domain.Source{}, nil
}

type spyArticleRepo struct {
	articles []domain.Article
	article  domain.Article
	calls    int
}

func (r *spyArticleRepo) GetByTabID(ctx context.Context, tabID int64, limit int) ([]domain.Article, error) {
	r.calls++
	return r.articles, nil
}
func (r *spyArticleRepo) GetByID(ctx context.Context, id int64) (domain.Article, error) {
	r.calls++
	return r.article, nil
}

// Spy-кэш: имитирует Redis
type spyArticleCache struct {
	data     map[int64]domain.Article
	setCalls int
}

func (s *spyArticleCache) GetArticle(ctx context.Context, id int64) (domain.Article, bool, error) {
	val, ok := s.data[id]
	if !ok {
		return domain.Article{}, false, nil
	}
	return val, true, nil
}

func (s *spyArticleCache) SetArticle(ctx context.Context, article domain.Article) error {
	s.setCalls++
	s.data[article.ID] = article
	return nil
}

func TestNewsService_GetArticle(t *testing.T) {
	sampleArticle := domain.Article{ID: 42, Title: "Go Testing"}

	tests := []struct {
		name          string
		articleID     int64
		initialCache  map[int64]domain.Article // что уже лежит в кэше до вызова
		dbArticle     domain.Article           // что вернёт БД, если в кэше пусто
		want          domain.Article           // какую статью ждём в ответе
		wantErr       error
		wantDBCalls   int // сколько раз должны сходить в БД
		wantCacheSets int // сколько раз должны записать в кэш
	}{
		{
			name:          "Cache Hit — статья есть в кэше, в БД не ходим",
			articleID:     42,
			initialCache:  map[int64]domain.Article{42: sampleArticle},
			dbArticle:     domain.Article{},
			want:          sampleArticle,
			wantErr:       nil,
			wantDBCalls:   0,
			wantCacheSets: 0,
		},
		{
			name:          "Cache Miss — в кэше пусто, идём в БД и кладём в кэш",
			articleID:     42,
			initialCache:  map[int64]domain.Article{},
			dbArticle:     sampleArticle,
			want:          sampleArticle,
			wantErr:       nil,
			wantDBCalls:   1,
			wantCacheSets: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tabRepo := &stubTabRepo{} // пустышка, GetArticle не трогает вкладки
			articleRepo := &spyArticleRepo{article: tt.dbArticle}
			cache := &spyArticleCache{data: tt.initialCache}
			publisher := &dummyPublisher{}

			s := service.NewNewsService(tabRepo, articleRepo, publisher, cache)

			got, err := s.GetArticle(context.Background(), tt.articleID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetArticle() got = %v, want %v", got, tt.want)
			}
			if articleRepo.calls != tt.wantDBCalls {
				t.Errorf("DB calls: got %d, want %d", articleRepo.calls, tt.wantDBCalls)
			}
			if cache.setCalls != tt.wantCacheSets {
				t.Errorf("cache Set calls: got %d, want %d", cache.setCalls, tt.wantCacheSets)
			}
		})
	}
}

func TestNewsService_GetTabArticles(t *testing.T) {
	sampleArticles := []domain.Article{
		{ID: 42, Title: "Go Testing"},
	}

	tests := []struct {
		name        string
		requestID   int64
		ownerID     int64
		dbArticles  []domain.Article
		want        []domain.Article
		wantErr     error
		wantDBCalls int
	}{
		{
			name:        "Владелец успешно получил статьи",
			requestID:   99,
			ownerID:     99,
			dbArticles:  sampleArticles,
			want:        sampleArticles,
			wantErr:     nil,
			wantDBCalls: 1,
		},
		{
			name:        "Пользователю не принадлежат статьи, получаем ошибку",
			requestID:   10,
			ownerID:     99,
			dbArticles:  sampleArticles,
			want:        nil,
			wantErr:     domain.ErrForbidden,
			wantDBCalls: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tabRepo := &stubTabRepo{tab: domain.Tab{ID: 1, UserID: tt.ownerID}}
			articleRepo := &spyArticleRepo{articles: tt.dbArticles}
			cache := &spyArticleCache{data: make(map[int64]domain.Article)}
			publisher := &dummyPublisher{}

			s := service.NewNewsService(tabRepo, articleRepo, publisher, cache)

			got, err := s.GetTabArticles(context.Background(), tt.requestID, 1)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if articleRepo.calls != tt.wantDBCalls {
				t.Errorf("DB calls: got %d, want %d", articleRepo.calls, tt.wantDBCalls)
			}
			if tt.wantErr == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetTabArticles() got = %v, want %v", got, tt.want)
			}
		})
	}
}
