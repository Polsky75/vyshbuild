# vyshbuild

## Назначение

Учебный проект по дисциплине «Конструирование программного обеспечения»
(НИУ ВШЭ, ФКН): микросервисный прототип сервиса «ВышBuild». Студент
загружает работу, система сохраняет файл, синхронно проверяет его «на
собираемость» и отдаёт отчёт. Преподаватель читает отчёты по заданию.

Три сервиса: `store` — файлы, `analyze` — проверка и отчёты, `gateway` —
единая точка входа и оркестрация сценария.

## Стек

- Go 1.23, только стандартная библиотека.
- HTTP/JSON, синхронные вызовы между сервисами.
- Docker и Docker Compose.
- Postman-коллекция для ключевых API.

## Быстрый старт

### Docker Compose

```sh
docker compose up --build
# шлюз слушает http://localhost:8080
```

### Локально, без Docker

```sh
go build ./...

go run ./cmd/store   -addr :8081 -data ./data &
go run ./cmd/analyze -addr :8082 -store-url http://127.0.0.1:8081 &
go run ./cmd/gateway -addr :8080 \
  -store-url http://127.0.0.1:8081 \
  -analyze-url http://127.0.0.1:8082
```

Проверка:

```sh
go test ./...
go vet ./...

printf 'package main\n\nfunc main() {}\n' > /tmp/main.go
curl -F student=ivanov -F assignment_id=hw-1 -F file=@/tmp/main.go \
     http://localhost:8080/api/submissions
```

## Структура

```text
cmd/
  store/      сервис хранения файлов
  analyze/    сервис проверки и отчётов
  gateway/    шлюз: оркестрация сценария сдачи
internal/
  model/      общие структуры и статусы
  httpx/      JSON-ответы, ошибки, запуск HTTP-сервера
  files/      хранилище артефактов и HTTP сервиса хранения
  builds/     правила проверки, анализатор, отчёты, HTTP сервиса анализа
  gateway/    сценарий сдачи и HTTP шлюза
  clients/    HTTP-клиенты к store и analyze
  upstream/   общие ошибки взаимодействия сервисов
  id/         генератор номеров объектов
deploy/       Dockerfile для трёх сервисов
postman/      коллекция запросов
docs/         архитектура, API, правила проверки, задание
```

## Документация

- [Архитектура](docs/architecture.md) — сервисы, сценарий, отказы, SOLID
- [API](docs/api.md) — запросы и ответы
- [Проверка на собираемость](docs/build-check.md) — правила и оценка
- [Задание для самостоятельной работы](docs/next-steps.md) — аналитика и README
- [ADR 001](docs/decisions/001-microservices.md) — почему три сервиса
- [Журнал промтов](PROMPTS.md)

## Статус и roadmap

- [x] приём сдачи: метаданные и файл
- [x] хранение артефактов на диске
- [x] синхронная проверка и отчёт
- [x] выдача сдачи и отчёта через шлюз
- [x] обработка отказов: `503` для хранения, `502` для анализа
- [x] Dockerfile и `docker-compose.yml`
- [x] Postman-коллекция
- [ ] **аналитика по заданию** — задание пользователю, см. [docs/next-steps.md](docs/next-steps.md)
- [ ] **README** — пользователь пишет сам, см. [docs/next-steps.md](docs/next-steps.md)
- [ ] идеи на развитие: повторные сдачи, правила под язык, S3, визуализация

## История изменений

| Дата | Что изменилось | Ссылка |
|---|---|---|
| 2026-12-06 | Первая версия: три сервиса, проверка, Docker, Postman | [ADR 001](docs/decisions/001-microservices.md) |
