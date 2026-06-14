package domain

import (
	"context"
	"time"
)

// Cache is the caching port (implemented by Redis in the pkg layer).
// Get returns (value, found, error); a cache miss is (\"\", false, nil).
type Cache interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}
