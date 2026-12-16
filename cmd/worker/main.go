package main

import (
	"context"
	"log"
	"news-hub/internal/broker"
	"news-hub/internal/cache"
	"news-hub/internal/parser"
	"news-hub/internal/repository"
	"news-hub/internal/service"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"
)

const updateNewsInterval = time.Minute * 30
const cacheTTL = 15 * time.Minute

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	_ = godotenv.Load(".env")
	dsn := os.Getenv("DATABASE_URL")
	rabbitURL := os.Getenv("RABBITMQ_URL")
	redisAddr := os.Getenv("REDIS_ADDR")

	// 1. Подключаемся к PostgreSQL
	pool, err := repository.NewPostgresPool(ctx, dsn)
	if err != nil {
		log.Fatalf("postgres connection error: %v", err)
	}
	defer pool.Close()

	articleRepo := repository.NewPostgresArticleRepo(pool)

	//2. Инициализируем RSS и Readability
	fetcher := parser.NewArticleFetcher()

	//3. Подключаемся к RabbitMQ
	rmq, err := broker.NewRabbitMQ(rabbitURL)
	if err != nil {
		log.Fatalf("rabbitmq connection error: %v", err)
	}
	defer rmq.Close()
	log.Println("Worker запущен и ждет задачи из очереди...")

	//Инициализация Redis
	redisCache, err := cache.NewRedisCache(ctx, redisAddr, cacheTTL)
	if err != nil {
		log.Fatalf("failed to connect redis :%v", err)
	}
	defer redisCache.Close()

	//4. Инициализируем планировщик (Fetcher новостей)
	tabRepo := repository.NewPostgresTabRepo(pool)
	feedScheduler := service.NewFeedScheduler(tabRepo, rmq, updateNewsInterval)
	go feedScheduler.Start(ctx)

	//5. Запускаем потоковое чтение задач из очереди
	err = rmq.Consume(ctx, func(ctx context.Context, task broker.FetchTask) error {
		log.Printf("Начинаю парсинг источника #%d (%s)", task.SourceID, task.FeedURL)

		articles, err := fetcher.Fetch(ctx, task.FeedURL)
		if err != nil {
			log.Printf("Ошибка парсинга %s: %v", task.FeedURL, err)
			return err
		}

		savedCount := 0
		for _, article := range articles {
			article.SourceID = task.SourceID // Привязываем статью к источнику из задачи

			isNew, err := articleRepo.SaveIfNew(ctx, article)
			if err != nil {
				log.Printf("Ошибка сохранения статьи %q:%v", article.Title, err)
				continue
			}
			if isNew {
				savedCount++
			}
		}

		err = redisCache.PublishFeedUpdated(ctx, task.SourceID)
		if err != nil {
			log.Printf("Ошибка отправки сообщения webSocket %v", err)
		}

		log.Printf("Готово! Источник #%d: получено %d, сохранено новых: %d",
			task.SourceID, len(articles), savedCount)
		return nil
	})

	if err != nil {
		log.Fatalf("worker stopped with error: %v", err)
	}
}
