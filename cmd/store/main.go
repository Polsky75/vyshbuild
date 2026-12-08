// Команда store запускает сервис хранения файлов.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Polsky75/vyshbuild/internal/config"
	"github.com/Polsky75/vyshbuild/internal/files"
	"github.com/Polsky75/vyshbuild/internal/httpx"
)

func main() {
	addr := flag.String("addr", ":8081", "адрес HTTP")
	dir := flag.String("data", "./data", "каталог хранения файлов")
	limitMB := flag.Int64("limit-mb", 20, "предел размера файла в мегабайтах")
	totalMB := flag.Int64("total-mb", 100, "общий предел хранилища в мегабайтах")
	flag.Parse()

	if err := config.Check(
		config.Addr(*addr),
		config.LimitMB(*limitMB),
		config.TotalMB(*totalMB),
	); err != nil {
		fmt.Fprintf(os.Stderr, "конфигурация: %v\n", err)
		os.Exit(2)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	repository, err := files.NewLocalRepository(*dir)
	if err != nil {
		logger.Error("каталог хранения", "ошибка", err)
		os.Exit(1)
	}

	service := files.NewService(repository, *limitMB<<20, *totalMB<<20)
	handler := files.NewServer(service).Handler()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := httpx.Serve(ctx, *addr, handler, logger); err != nil {
		logger.Error("сервис хранения остановлен", "ошибка", err)
		os.Exit(1)
	}
}
