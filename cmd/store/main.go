// Команда store запускает сервис хранения файлов.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Polsky75/vyshbuild/internal/files"
	"github.com/Polsky75/vyshbuild/internal/httpx"
)

func main() {
	addr := flag.String("addr", ":8081", "адрес HTTP")
	dir := flag.String("data", "./data", "каталог хранения файлов")
	limitMB := flag.Int64("limit-mb", 20, "предел размера файла в мегабайтах")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	repository, err := files.NewLocalRepository(*dir)
	if err != nil {
		logger.Error("каталог хранения", "ошибка", err)
		os.Exit(1)
	}

	service := files.NewService(repository, *limitMB<<20)
	handler := files.NewServer(service, repository).Handler()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := httpx.Serve(ctx, *addr, handler, logger); err != nil {
		logger.Error("сервис хранения остановлен", "ошибка", err)
		os.Exit(1)
	}
}
