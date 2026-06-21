package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"urlwatch/internal/domain"
	"urlwatch/internal/store"
)

type fakeChecker struct{}

func (f *fakeChecker) Check(ctx context.Context, url string) domain.CheckResult {
	return domain.CheckResult{
		URL:        url,
		StatusCode: 200,
		OK:         true,
		LatencyMS:  1,
	}
}

func TestCreateCheckReturnsCreated(t *testing.T) {
	s := store.NewMemoryStore()
	h := NewHandler(s, &fakeChecker{})

	payload := CheckRequest{
		URLs: []string{"https://example.test"},
		Options: Options{
			Concurrency: 1,
			TimeoutMS:   1000,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/checks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.CreateCheck(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rr.Code, rr.Body.String())
	}

	var batch domain.Batch
	if err := json.NewDecoder(rr.Body).Decode(&batch); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if batch.ID == "" {
		t.Fatal("expected batch ID")
	}

	if batch.Summary.Total != 1 {
		t.Fatalf("expected summary total 1, got %d", batch.Summary.Total)
	}
}

func TestGetCheckUnknownReturnsNotFound(t *testing.T) {
	s := store.NewMemoryStore()
	h := NewHandler(s, &fakeChecker{})

	req := httptest.NewRequest(http.MethodGet, "/v1/checks/unknown", nil)
	rr := httptest.NewRecorder()

	h.GetCheck(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}
