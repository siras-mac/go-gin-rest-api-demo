package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/domain"
)

// --- In-memory fakes for the ports ---

type fakeProductRepo struct {
	items        map[int64]*domain.Product
	createCalled bool
}

func (f *fakeProductRepo) Create(_ context.Context, p *domain.Product) error {
	f.createCalled = true
	p.ID = 1
	return nil
}
func (f *fakeProductRepo) GetByID(_ context.Context, id int64) (*domain.Product, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeProductRepo) List(_ context.Context, _, _ int) ([]domain.Product, error) {
	return nil, nil
}
func (f *fakeProductRepo) Update(_ context.Context, _ *domain.Product) error { return nil }
func (f *fakeProductRepo) Delete(_ context.Context, _ int64) error          { return nil }

type fakeCache struct {
	store map[string]string
}

func (c *fakeCache) Get(_ context.Context, key string) (string, bool, error) {
	v, ok := c.store[key]
	return v, ok, nil
}
func (c *fakeCache) Set(_ context.Context, key, value string, _ time.Duration) error {
	c.store[key] = value
	return nil
}
func (c *fakeCache) Delete(_ context.Context, key string) error {
	delete(c.store, key)
	return nil
}

func TestGetByID_PopulatesCacheOnMiss(t *testing.T) {
	repo := &fakeProductRepo{items: map[int64]*domain.Product{1: {ID: 1, Name: "Starter", Price: 199}}}
	cache := &fakeCache{store: map[string]string{}}
	uc := NewProductUsecase(repo, cache)

	product, err := uc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if product.Name != "Starter" {
		t.Errorf("expected Starter, got %s", product.Name)
	}
	if _, ok := cache.store["product:1"]; !ok {
		t.Error("expected the product to be cached after a miss")
	}
}

func TestGetByID_NotFound(t *testing.T) {
	uc := NewProductUsecase(&fakeProductRepo{items: map[int64]*domain.Product{}}, &fakeCache{store: map[string]string{}})

	_, err := uc.GetByID(context.Background(), 99)
	if err != domain.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCreate_DelegatesToRepository(t *testing.T) {
	repo := &fakeProductRepo{items: map[int64]*domain.Product{}}
	uc := NewProductUsecase(repo, &fakeCache{store: map[string]string{}})

	if err := uc.Create(context.Background(), &domain.Product{Name: "New", Price: 5}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repo.createCalled {
		t.Error("expected Create to call the repository")
	}
}
