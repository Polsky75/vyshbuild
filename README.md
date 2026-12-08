# ВышBuild

Сервис приёма студенческих работ «на сборку»: студент загружает файл,
система сохраняет его, синхронно проверяет и возвращает отчёт.
Проект состоит из трёх сервисов на Go.

| Сервис    | Что делает                      | Порт |
| --------- | ------------------------------- | ---- |
| `store`   | хранит файлы и метаданные       | 8081 |
| `analyze` | проверяет сдачи, хранит отчёты  | 8082 |
| `gateway` | единая точка входа, оркестрация | 8080 |

## Требования

- Go 1.23 или новее — для локального запуска.
- Docker и Docker Compose — для запуска в контейнерах.
- Свободные порты 8080, 8081, 8082 при локальном запуске.

## Запуск в Docker

```sh
docker compose up --build
# то же самое через Makefile:
make up
```

Собираются три образа из одного `deploy/Dockerfile`. Наружу открыт только
шлюз: http://localhost:8080. Compose сначала ждёт готовности `store` и
`analyze` по `/healthz`, потом стартует шлюз.

Проверка живости:

```sh
curl -s http://localhost:8080/healthz
# {"status":"ok"}
```

Сдача работы:

```sh
curl -F student=ivanov -F assignment_id=hw-1 -F file=@examples/main.go \
     http://localhost:8080/api/submissions
```

Ответ `201 Created`:

```json
{
  "submission": {"id": "…", "status": "accepted", "report_id": "…"},
  "report": {
    "status": "passed",
    "score": 0.88,
    "checks": [{"name": "entry-point", "status": "passed", "details": "точка входа в main.go"}]
  }
}
```

Логи и остановка:

```sh
docker compose logs -f     # логи всех сервисов
docker compose down        # остановить контейнеры
docker compose down -v     # остановить и удалить том с файлами
```

## Запуск без Docker

Три процесса в трёх терминалах из корня проекта:

```sh
# 1. хранение файлов
go run ./cmd/store   -addr :8081 -data ./data

# 2. проверка сдач
go run ./cmd/analyze -addr :8082 -store-url http://127.0.0.1:8081

# 3. шлюз
go run ./cmd/gateway -addr :8080 \
  -store-url http://127.0.0.1:8081 \
  -analyze-url http://127.0.0.1:8082
```

Файлы сдач сохраняются в `./data`. Запросы и ответы — те же, что в разделе
про Docker, только шлюз слушает `http://localhost:8080`.

Полезные флаги:

| Флаг           | Сервисы              | По умолчанию                | Смысл                           |
| -------------- | -------------------- | --------------------------- | ------------------------------- |
| `-addr`        | все                  | `:8080` / `:8081` / `:8082` | адрес HTTP                      |
| `-data`        | `store`              | `./data`                    | каталог хранения файлов         |
| `-store-url`   | `analyze`, `gateway` | `http://127.0.0.1:8081`     | адрес сервиса хранения          |
| `-analyze-url` | `gateway`            | `http://127.0.0.1:8082`     | адрес сервиса анализа           |
| `-timeout`     | `analyze`, `gateway` | `5s`                        | таймаут вызовов между сервисами |
| `-limit-mb`    | все                  | `20`                        | предел размера файла, МБ        |

Флаги проверяются при старте: адрес без порта, `-limit-mb` ≤ 0,
`-timeout` ≤ 0 или адрес сервиса без `http://` завершают программу с
сообщением и кодом выхода 2.

## Тесты

```sh
go test ./...
go vet ./...
```

Покрытие:

```sh
go test -coverpkg=./internal/... -cover ./internal/...
```

## Postman

Коллекция лежит в `postman/vyshbuild.postman_collection.json` и покрывает все
ключевые запросы, включая сводку по заданию.

1. Postman → **Import** → **File** → выбрать `postman/vyshbuild.postman_collection.json`.
2. Открыть переменные коллекции (вкладка **Variables**) и проверить `baseUrl`:
   `http://localhost:8080`.
3. Запустить **Сдать работу**. Запрос сам заполнит `submissionId`, `reportId`
   и `fileId` из ответа — остальные запросы сразу готовы к запуску.
4. Файл для сдачи — `examples/main.go`, он лежит в репозитории.

Вся коллекция проходится одним нажатием: **Run** (Collection Runner) —
запросы выполняются по порядку, от проверки живости до сводки.

Если Postman пишет `ENOENT … /Users/<вы>/Postman/files/examples/main.go`, он
ищет файл в своей рабочей папке. Выберите файл вручную в строке `file` или
скопируйте `examples/main.go` в `~/Postman/files/examples/`.

То же из терминала через newman:

```sh
npx newman run postman/vyshbuild.postman_collection.json --working-dir .
```

## Карточка билда

Отчёт открывается как HTML-страница:

```text
http://localhost:8080/api/reports/<номер отчёта>/card
```

На карточке статус (зелёное «Собран» или красное «Не собран»), процент,
список проверок и данные файла. Номер отчёта — поле `report.id` в ответе на
сдачу; в Postman он попадает в переменную `reportId` автоматически.

## Документация

- [API](docs/api.md) — запросы и ответы
- [Архитектура](docs/architecture.md) — сервисы, сценарий, отказы
- [Проверка на собираемость](docs/build-check.md) — правила и оценка
