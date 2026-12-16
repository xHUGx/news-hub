package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"news-hub/internal/broker"
	"news-hub/internal/cache"
	"news-hub/internal/repository"
	"news-hub/internal/service"
	transportHTTP "news-hub/internal/transport/http"
	"news-hub/internal/transport/ws"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const tokenTTL = 24 * time.Hour
const cacheTTL = 15 * time.Minute

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	//Initialization of Database
	_ = godotenv.Load(".env")
	dsn := os.Getenv("DATABASE_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	redisAddr := os.Getenv("REDIS_ADDR")

	pool, err := repository.NewPostgresPool(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	log.Println("Успешно подключились к PostgreSQL")

	//Initialization of MessageBroker
	rabbitURL := os.Getenv("RABBITMQ_URL")
	rmq, err := broker.NewRabbitMQ(rabbitURL)
	if err != nil {
		log.Fatalf("failed to connect rabbitmq :%v", err)
	}
	defer rmq.Close()

	//Initialization of services
	articleRepo := repository.NewPostgresArticleRepo(pool)
	tabRepo := repository.NewPostgresTabRepo(pool)
	userRepo := repository.NewPostgresUserRepo(pool)

	redisCache, err := cache.NewRedisCache(ctx, redisAddr, cacheTTL)
	if err != nil {
		log.Fatalf("failed to connect redis :%v", err)
	}
	defer redisCache.Close()

	wsHub := ws.NewHub()
	type wsEvent struct {
		Event    string `json:"event"`
		SourceID int64  `json:"source_id"`
	}
	updated := redisCache.SubscribeFeedUpdated(ctx)
	go func() {
		for rawID := range updated {
			sourceID, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil {
				log.Printf("invalid sourceID from redis : %v", err)
				continue
			}

			payload, err := json.Marshal(wsEvent{
				Event:    "feed_updated",
				SourceID: sourceID,
			})
			if err != nil {
				log.Printf("marshal ws event: %v", err)
				continue
			}
			wsHub.Broadcast(payload)
		}
	}()

	newsService := service.NewNewsService(tabRepo, articleRepo, rmq, redisCache)
	authService := service.NewAuthService(userRepo, jwtSecret, tokenTTL)

	handler := transportHTTP.NewHandler(authService, newsService, wsHub.ServeWS)
	router := handler.RegisterRoutes()

	log.Println("API сервер запущен на :8080...")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
