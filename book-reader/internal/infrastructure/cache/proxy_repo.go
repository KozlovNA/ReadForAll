package cache

import (
	"book-reader/internal/domain"
	"context"
	"fmt"
	"sync"
)

type CachedBookRepository struct {
	baseRepo domain.BookRepository
	cache    map[string]*domain.Book
	mu       sync.RWMutex
}

func NewCachedBookRepository(base domain.BookRepository) *CachedBookRepository {
	return &CachedBookRepository{
		baseRepo: base,
		cache:    make(map[string]*domain.Book),
	}
}

func (c *CachedBookRepository) GetByID(ctx context.Context, id string) (*domain.Book, error) {
	c.mu.RLock()
	if cachedBook, found := c.cache[id]; found {
		c.mu.RUnlock()
		fmt.Printf("[CACHE PROXY] book ID:%s has been found in cache\n", id)
		return cachedBook, nil
	}
	c.mu.RUnlock()

	fmt.Printf("[CACHE PROXY] book ID:%s has NOT been found in cache, procced in db\n", id)

	book, err := c.baseRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.cache[id] = book
	c.mu.Unlock()

	return book, nil
}

func (c *CachedBookRepository) GetAll(ctx context.Context) ([]domain.Book, error) {
	return c.baseRepo.GetAll(ctx)
}

func (c *CachedBookRepository) Save(ctx context.Context, b *domain.Book) error {
	if err := c.baseRepo.Save(ctx, b); err != nil {
		return err
	}
	c.mu.Lock()
	c.cache[b.ID] = b
	c.mu.Unlock()
	return nil
}
