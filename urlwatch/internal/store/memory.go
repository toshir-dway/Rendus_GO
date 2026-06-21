package store

import (
	"context"
	"sync"

	"urlwatch/internal/domain"
)

type MemoryStore struct {
	mu      sync.RWMutex
	batches map[string]domain.Batch
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		batches: make(map[string]domain.Batch),
	}
}

func (s *MemoryStore) Save(ctx context.Context, batch domain.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.batches[batch.ID] = batch
	return nil
}

func (s *MemoryStore) Get(ctx context.Context, id string) (domain.Batch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	batch, ok := s.batches[id]
	if !ok {
		return domain.Batch{}, domain.ErrBatchNotFound
	}

	return batch, nil
}
