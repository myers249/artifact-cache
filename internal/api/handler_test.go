package api

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"artifact-cache/internal/cache"
)

type mockCache struct {
	data map[string][]byte
	err  error
}

func newMockCache() *mockCache {
	return &mockCache{
		data: make(map[string][]byte),
	}
}

func (m *mockCache) Put(key string, data []byte) error {
	if m.err != nil {
		return m.err
	}
	m.data[key] = data
	return nil
}

func (m *mockCache) Get(key string) ([]byte, error) {
	if m.err != nil {
		return nil, m.err
	}

	data, ok := m.data[key]
	if !ok {
		return nil, cache.ErrCacheMiss
	}

	return data, nil
}

func TestPut(t *testing.T) {
	c := newMockCache()
	handler := NewHandler(c)

	data := []byte("artifact contents")

	req := httptest.NewRequest(http.MethodPut, "/cache/build-output", bytes.NewReader(data))
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if !bytes.Equal(c.data["build-output"], data) {
		t.Errorf("Stored data = %q, want %q", c.data["build-output"], data)
	}
}

func TestGet(t *testing.T) {
	c := newMockCache()
	handler := NewHandler(c)

	data := []byte("artifact contents")
	c.data["build-output"] = data

	req := httptest.NewRequest(http.MethodGet, "/cache/build-output", nil)
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if !bytes.Equal(rec.Body.Bytes(), data) {
		t.Errorf("Response body = %q, want %q", rec.Body.Bytes(), data)
	}
}

func TestGetMissingKey(t *testing.T) {
	c := newMockCache()
	handler := NewHandler(c)

	req := httptest.NewRequest(http.MethodGet, "/cache/nonexistent", nil)
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestPutStorageError(t *testing.T) {
	c := newMockCache()
	c.err = errors.New("storage failure")
	handler := NewHandler(c)

	req := httptest.NewRequest(http.MethodPut, "/cache/build-output", bytes.NewReader([]byte("data")))
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestGetStorageError(t *testing.T) {
	c := newMockCache()
	c.err = errors.New("storage failure")
	handler := NewHandler(c)

	req := httptest.NewRequest(http.MethodGet, "/cache/build-output", nil)
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestHealth(t *testing.T) {
	handler := NewHandler(&mockCache{})
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if body := rec.Body.String(); body != "OK" {
		t.Errorf("expected body %q, got %q", "OK", body)
	}
}

var _ Cache = (*mockCache)(nil)
