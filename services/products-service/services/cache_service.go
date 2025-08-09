package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheService struct {
	client *redis.Client
	ttl    time.Duration
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{
		client: client,
		ttl:    1 * time.Hour, // Default TTL
	}
}

func (s *CacheService) Get(ctx context.Context, key string, dest interface{}) error {
	val, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return fmt.Errorf("key not found")
	}
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(val), dest)
}

func (s *CacheService) Set(ctx context.Context, key string, value interface{}, ttl ...time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	expiration := s.ttl
	if len(ttl) > 0 {
		expiration = ttl[0]
	}

	return s.client.Set(ctx, key, data, expiration).Err()
}

func (s *CacheService) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return s.client.Del(ctx, keys...).Err()
}

func (s *CacheService) InvalidatePattern(ctx context.Context, pattern string) error {
	iter := s.client.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string
	
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	
	if err := iter.Err(); err != nil {
		return err
	}
	
	if len(keys) > 0 {
		return s.client.Del(ctx, keys...).Err()
	}
	
	return nil
}

func (s *CacheService) BuildProductKey(id int) string {
	return fmt.Sprintf("product:%d", id)
}

func (s *CacheService) BuildProductListKey(page, limit int, filter string) string {
	return fmt.Sprintf("products:page:%d:limit:%d:filter:%s", page, limit, filter)
}

func (s *CacheService) BuildCategoryKey() string {
	return "products:categories"
}

func (s *CacheService) BuildBrandKey() string {
	return "products:brands"
}