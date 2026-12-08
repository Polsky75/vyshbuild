// Команда gateway запускает единую точку входа для клиентов.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Polsky75/vyshbuild/internal/clients"
	"github.com/Polsky75/vyshbuild/internal/config"
	"github.com/Polsky75/vyshbuild/internal/gateway"
	"github.com/Polsky75/vyshbuild/internal/httpx"
)

func main() {
	addr := flag.String("addr", ":8080", "адрес HTTP")
	storeURL := flag.String("store-url", "http://127.0.0.1:8081", "адрес сервиса хранения")
	analyzeURL := flag.String("analyze-url", "http://127.0.0.1:8082", "адрес сервиса анализа")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут запросов к сервисам")
	limitMB := flag.Int64("limit-mb", 20, "предел размера файла в мегабайтах")
	flag.Parse()

	if err := config.Check(
		config.Addr(*addr),
		config.LimitMB(*limitMB),
		config.Timeout(*timeout),
		config.URL("store-url", *storeURL),
		config.URL("analyze-url", *analyzeURL),
	); err != nil {
		fmt.Fprintf(os.Stderr, "конфигурация: %v\n", err)
		os.Exit(2)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	service := gateway.NewService(
		clients.NewStore(*storeURL, *timeout),
		clients.NewAnalyze(*analyzeURL, *timeout),
		gateway.NewMemorySubmissions(),
		*limitMB<<20,
	)
	handler := gateway.NewServer(service).Handler()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := httpx.Serve(ctx, *addr, handler, logger); err != nil {
		logger.Error("шлюз остановлен", "ошибка", err)
		os.Exit(1)
	}
}
