package parser

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"news-hub/internal/domain"
	"time"

	readability "github.com/go-shiori/go-readability"
	"github.com/mmcdole/gofeed"
)

const articlesAmount = 5
const unaccountableLengthOfArticle = 200

type ArticleFetcher struct {
	httpClient *http.Client
	feedParser *gofeed.Parser
}

func NewArticleFetcher() *ArticleFetcher {
	client := &http.Client{Timeout: 15 * time.Second}
	fp := gofeed.NewParser()
	fp.Client = client

	return &ArticleFetcher{
		httpClient: client,
		feedParser: fp,
	}
}

func (f *ArticleFetcher) Fetch(ctx context.Context, feedURL string) ([]domain.Article, error) {
	// 1. Скачиваем и парсим XML-ленту с учётом контекста
	feed, err := f.feedParser.ParseURLWithContext(feedURL, ctx)
	if err != nil {
		return nil, fmt.Errorf("parse feed: %w", err)
	}
	var articles []domain.Article
	// Берём для примера первые 5 свежих записей, чтобы не нагружать сайт
	for i, item := range feed.Items {
		if i >= articlesAmount {
			break
		}

		// 2. Скачиваем полную страницу и вырезаем лишнюю вёрстку (Reader Mode)
		cleanHTML, err := f.extractCleanArticle(ctx, item.Link)
		if err != nil {
			// Если одна страница не открылась, логируем/пропускаем, но не роняем весь цикл
			continue
		}
		pubDate := time.Now()
		if item.PublishedParsed != nil {
			pubDate = *item.PublishedParsed
		}

		articles = append(articles, domain.Article{
			Title:       item.Title,
			Summary:     item.Description,
			Content:     cleanHTML,
			OriginalURL: item.Link,
			PublishedAt: pubDate,
		})
	}
	return articles, nil
}

func (f *ArticleFetcher) extractCleanArticle(ctx context.Context, rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse url: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	// Некоторые сайты блокируют запросы без User-Agent
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; PersonalReader/1.0)")

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch article: %w", err)
	}
	defer resp.Body.Close()

	// Превращаем сырой HTML-поток в очищенную статью
	article, err := readability.FromReader(resp.Body, parsedURL)
	if err != nil {
		return "", fmt.Errorf("parse article: %w", err)
	} else if len(article.TextContent) < unaccountableLengthOfArticle {
		return "", fmt.Errorf("parse article: content too short")
	}
	return article.Content, nil
}
