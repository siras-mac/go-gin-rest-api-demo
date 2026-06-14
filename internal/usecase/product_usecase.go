package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/domain"
)

const productCacheTTL = 60 * time.Second

// ProductUsecase holds the business logic for products, sitting between the
// HTTP handlers and the repository/cache ports.
type ProductUsecase struct {
	repo  domain.ProductRepository
	cache domain.Cache
}

func NewProductUsecase(repo domain.ProductRepository, cache domain.Cache) *ProductUsecase {
	return &ProductUsecase{repo: repo, cache: cache}
}

func (u *ProductUsecase) Create(ctx context.Context, p *domain.Product) error {
	return u.repo.Create(ctx, p)
}

// GetByID reads through Redis: cache hit returns immediately; a miss loads from
// the repository and warms the cache.
func (u *ProductUsecase) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	key := fmt.Sprintf("product:%d", id)

	if value, found, err := u.cache.Get(ctx, key); err == nil && found {
		var cached domain.Product
		if json.Unmarshal([]byte(value), &cached) == nil {
			return &cached, nil
		}
	}

	product, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if encoded, err := json.Marshal(product); err == nil {
		_ = u.cache.Set(ctx, key, string(encoded), productCacheTTL)
	}
	return product, nil
}

func (u *ProductUsecase) List(ctx context.Context, limit, offset int) ([]domain.Product, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return u.repo.List(ctx, limit, offset)
}

func (u *ProductUsecase) Update(ctx context.Context, p *domain.Product) error {
	if err := u.repo.Update(ctx, p); err != nil {
		return err
	}
	_ = u.cache.Delete(ctx, fmt.Sprintf("product:%d", p.ID))
	return nil
}

func (u *ProductUsecase) Delete(ctx context.Context, id int64) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = u.cache.Delete(ctx, fmt.Sprintf("product:%d", id))
	return nil
}
