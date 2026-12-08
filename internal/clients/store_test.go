package clients_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Polsky75/vyshbuild/internal/clients"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

func TestStoreReportsStorageFull(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInsufficientStorage)
		_, _ = w.Write([]byte(`{"error":"хранилище заполнено"}`))
	}))
	t.Cleanup(server.Close)

	client := clients.NewStore(server.URL, 2*time.Second)
	_, err := client.Save(context.Background(), "main.go", []byte("package main\n"))
	if !errors.Is(err, upstream.ErrStorageFull) {
		t.Errorf("ошибка = %v, ожидался upstream.ErrStorageFull", err)
	}
}
