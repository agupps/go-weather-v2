package poller

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisLocker struct {
	client *redis.Client
	uid    uuid.UUID
	logger *slog.Logger
}

func NewRedisLocker(client *redis.Client, logger *slog.Logger) *RedisLocker {
	return &RedisLocker{
		client: client,
		logger: logger,
		uid:    uuid.New(),
	}
}

const (
	lockKey = "poller:lock"
	timeout = 5 * time.Second
)

func (r *RedisLocker) Lock(ctx context.Context) bool {
	str, err := r.client.Get(ctx, lockKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			set, err := r.client.SetNX(ctx, lockKey, r.uid.String(), timeout).Result()
			if err != nil {
				return false
			}
			if set {
				r.logger.Info("lock acquired")
				return true
			}
		} else {
			r.logger.Error("redis hit some error", "error", err)
			return false
		}
	}
	r.logger.Info("lock is currently held")
	if str == r.uid.String() {
		if _, err := r.client.Expire(ctx, lockKey, timeout).Result(); err != nil {
			r.logger.Error("error updating lock expiration", "error", err)
			return false
		}
		r.logger.Info("lock retained")
		return true
	}
	r.logger.Info("lock is held by different thread")
	return false
}
