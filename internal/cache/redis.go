package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"news-hub/internal/domain"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisCache(ctx context.Context, addr string, ttl time.Duration) (*RedisCache, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	err := rdb.Ping(ctx).Err()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}
	fmt.Println("Connected to Redis successfully!")

	return &RedisCache{client: rdb, ttl: ttl}, nil
}

func (r *RedisCache) Close() error {
	return r.client.Close()
}

func (r *RedisCache) GetArticle(ctx context.Context, id int64) (domain.Article, bool, error) {
	key := fmt.Sprintf("article:%d", id)

	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return domain.Article{}, false, nil
	}
	if err != nil {
		return domain.Article{}, false, fmt.Errorf("redis get: %w", err)
	}

	var article domain.Article
	err = json.Unmarshal([]byte(val), &article)
	if err != nil {
		return domain.Article{}, false, fmt.Errorf("json unmarshal: %w", err)
	}
	return article, true, nil
}

func (r *RedisCache) SetArticle(ctx context.Context, article domain.Article) error {
	key := fmt.Sprintf("article:%d", article.ID)

	data, err := json.Marshal(article)
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}

	_, err = r.client.Set(ctx, key, string(data), r.ttl).Result()
	if err != nil {
		return fmt.Errorf("redis set: %w", err)
	}
	return nil
}

func (r *RedisCache) PublishFeedUpdated(ctx context.Context, sourceID int64) error {
	published := r.client.Publish(ctx, "feed:updated", sourceID)
	return published.Err()
}

func (r *RedisCache) SubscribeFeedUpdated(ctx context.Context) <-chan string {
	out := make(chan string)
	pubsub := r.client.Subscribe(ctx, "feed:updated")
	go func() {
		defer close(out)
		defer pubsub.Close()

		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				out <- msg.Payload
			}
		}
	}()
	return out
}
