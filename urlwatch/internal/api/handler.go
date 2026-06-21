package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"urlwatch/internal/domain"
	"urlwatch/internal/pool"
)

type Handler struct {
	store   domain.Store
	checker domain.Checker
}

func NewHandler(store domain.Store, checker domain.Checker) *Handler {
	return &Handler{
		store:   store,
		checker: checker,
	}
}

func (h *Handler) CreateCheck(w http.ResponseWriter, r *http.Request) {
	var req CheckRequest
	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if len(req.URLs) == 0 {
		http.Error(w, "no urls provided", http.StatusBadRequest)
		return
	}

	if len(req.URLs) > 100 {
		http.Error(w, "too many urls", http.StatusBadRequest)
		return
	}

	if req.Options.Concurrency == 0 {
		req.Options.Concurrency = 8
	} else if req.Options.Concurrency < 1 || req.Options.Concurrency > 100 {
		http.Error(w, "invalid concurrency", http.StatusBadRequest)
		return
	}

	if req.Options.TimeoutMS == 0 {
		req.Options.TimeoutMS = 5000
	} else if req.Options.TimeoutMS < 1 || req.Options.TimeoutMS > 60000 {
		http.Error(w, "invalid timeout", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		time.Duration(req.Options.TimeoutMS)*time.Millisecond,
	)
	defer cancel()

	start := time.Now()

	results := pool.Run(
		ctx,
		h.checker,
		req.URLs,
		req.Options.Concurrency,
	)

	summary := domain.Summary{
		Total: len(results),
	}

	for _, result := range results {
		if result.OK {
			summary.Up++
		} else {
			summary.Down++
		}
	}

	summary.DurationMS = time.Since(start).Milliseconds()

	batch := domain.Batch{
		ID:        fmt.Sprintf("batch-%d", time.Now().UnixNano()),
		CreatedAt: time.Now(),
		Results:   results,
		Summary:   summary,
	}

	if err := h.store.Save(ctx, batch); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(batch)
}
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *Handler) GetCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	const prefix = "/v1/checks/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, prefix)
	if id == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	batch, err := h.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrBatchNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(batch)
}
