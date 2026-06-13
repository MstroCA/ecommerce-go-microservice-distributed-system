package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ecommerce/user-service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	userCacheTTL    = 15 * time.Minute
	userCachePrefix = "user:v1:"
)

type UserCache struct {
	client *redis.Client
}

func NewUserCache(client *redis.Client) *UserCache {
	return &UserCache{client: client}
}

func (c *UserCache) Set(ctx context.Context, user *entity.User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}
	return c.client.Set(ctx, c.key(user.ID), data, userCacheTTL).Err()
}

func (c *UserCache) Get(ctx context.Context, id uuid.UUID) (*entity.User, bool, error) {
	data, err := c.client.Get(ctx, c.key(id)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("get from cache: %w", err)
	}

	var user entity.User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, false, fmt.Errorf("unmarshal user: %w", err)
	}
	return &user, true, nil
}

func (c *UserCache) Delete(ctx context.Context, id uuid.UUID) error {
	return c.client.Del(ctx, c.key(id)).Err()
}

func (c *UserCache) key(id uuid.UUID) string {
	return userCachePrefix + id.String()
}
