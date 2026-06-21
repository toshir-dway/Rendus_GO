package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"urlwatch/internal/domain"
)

func TestMemoryStoreSaveAndGet(t *testing.T) {
	s := NewMemoryStore()
	batch := domain.Batch{
		ID:        "batch-1",
		CreatedAt: time.Now(),
		Results: []domain.CheckResult{
			{
				URL:        "https://example.com",
				StatusCode: 200,
				OK:         true,
				LatencyMS:  10,
			},
		},
		Summary: domain.Summary{
			Total:      1,
			Up:         1,
			Down:       0,
			DurationMS: 10,
		},
	}

	if err := s.Save(context.Background(), batch); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	got, err := s.Get(context.Background(), batch.ID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}

	if got.ID != batch.ID {
		t.Fatalf("expected ID %q, got %q", batch.ID, got.ID)
	}

	if len(got.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(got.Results))
	}
}

func TestMemoryStoreGetUnknown(t *testing.T) {
	s := NewMemoryStore()

	_, err := s.Get(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error for missing batch, got nil")
	}

	if !errors.Is(err, domain.ErrBatchNotFound) {
		t.Fatalf("expected ErrBatchNotFound, got %v", err)
	}
}
