package repository

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/codefuentes/credit-service/internal/domain"
)

type CachedClientRepository struct {
	base   ClientRepository
	redis  *redis.Client
	ttl    time.Duration
	logger *slog.Logger
}

func NewCachedClientRepository(base ClientRepository, redisClient *redis.Client, ttl time.Duration, logger *slog.Logger) *CachedClientRepository {
	return &CachedClientRepository{base: base, redis: redisClient, ttl: ttl, logger: logger}
}

func (r *CachedClientRepository) Create(ctx context.Context, c *domain.Client) error {
	if err := r.base.Create(ctx, c); err != nil {
		return err
	}
	r.set(ctx, c)
	return nil
}

func (r *CachedClientRepository) GetByID(ctx context.Context, id string) (*domain.Client, error) {
	if r.redis != nil {
		raw, err := r.redis.Get(ctx, r.key(id)).Result()
		if err == nil {
			var c domain.Client
			if err := json.Unmarshal([]byte(raw), &c); err == nil {
				return &c, nil
			}
		}
	}

	c, err := r.base.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	r.set(ctx, c)
	return c, nil
}

func (r *CachedClientRepository) set(ctx context.Context, c *domain.Client) {
	if r.redis == nil {
		return
	}
	raw, err := json.Marshal(c)
	if err != nil {
		r.logger.Warn("cache marshal failed", "error", err)
		return
	}
	if err := r.redis.Set(ctx, r.key(c.ID), raw, r.ttl).Err(); err != nil {
		r.logger.Warn("cache set failed", "error", err)
	}
}

func (r *CachedClientRepository) key(id string) string {
	return "client:" + id
}
