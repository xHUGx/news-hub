package main

import (
	"context"
	"log"
	"net/http"
	"news-hub/internal/broker"
	"news-hub/internal/repository"
	"news-hub/internal/service"
	transportHTTP "news-hub/internal/transport/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	//Initialization of Database
	dsn := "postgres://newshub_user:newshub_password@localhost:15432/newshub_db?sslmode=disable"
	jwtSecret := "MySecretKey"
	tokenTTL := 24 * time.Hour

	pool, err := repository.NewPostgresPool(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	log.Println("Успешно подключились к PostgreSQL")

	//Initialization of MessageBroker
	rabbitURL := "amqp://newshub_user:newshub_password@localhost:5672/"
	rmq, err := broker.NewRabbitMQ(rabbitURL)
	if err != nil {
		log.Fatalf("failed to connect rabbitmq :%v", err)
	}
	defer rmq.Close()

	//Initialization of services
	articleRepo := repository.NewPostgresArticleRepo(pool)
	tabRepo := repository.NewPostgresTabRepo(pool)
	userRepo := repository.NewPostgresUserRepo(pool)

	newsService := service.NewNewsService(tabRepo, articleRepo, rmq)
	authService := service.NewAuthService(userRepo, jwtSecret, tokenTTL)

	handler := transportHTTP.NewHandler(authService, newsService)
	router := handler.RegisterRoutes()

	log.Println("API сервер запущен на :8080...")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
