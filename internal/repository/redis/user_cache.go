package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Thuya-Myint/user-auth/internal/domain"
	"github.com/redis/go-redis/v9"
)

type UserCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewUserCache(client *redis.Client, ttl time.Duration) *UserCache {
	return &UserCache{
		client: client,
		ttl:    ttl,
	}
}

func (c *UserCache) SetUser(ctx context.Context, user *domain.User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, fmt.Sprintf("user:%s", user.ID.Hex()), data, c.ttl).Err()
}

func (c *UserCache) GetUser(ctx context.Context, id string) (*domain.User, error) {
	data, err := c.client.Get(ctx, fmt.Sprintf("user:%s", id)).Bytes()
	if err != nil {
		return nil, err
	}
	var user domain.User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *UserCache) DeleteUser(ctx context.Context, id string) error {
	return c.client.Del(ctx, fmt.Sprintf("user:%s", id)).Err()
}
