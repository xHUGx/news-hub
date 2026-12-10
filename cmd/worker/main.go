package main

import (
	"context"
	"log"
	"news-hub/internal/broker"
	"news-hub/internal/parser"
	"news-hub/internal/repository"
	"os"
	"os/signal"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	dsn := "postgres://newshub_user:newshub_password@localhost:15432/newshub_db?sslmode=disable"
	rabbitURL := "amqp://newshub_user:newshub_password@localhost:5672/"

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

	//4. Запускаем потоковое чтение задач из очереди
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
		log.Printf("Готово! Источник #%d: получено %d, сохранено новых: %d",
			task.SourceID, len(articles), savedCount)
		return nil
	})
	if err != nil {
		log.Fatalf("worker stopped with error: %v", err)
	}
}
