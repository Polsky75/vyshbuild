# API

Базовый адрес шлюза: `http://localhost:8080`. Все ответы — JSON, кроме
скачивания файла.

## POST /api/submissions

Принимает сдачу: поля формы `student`, `assignment_id`, файл `file`.

```sh
curl -F student=ivanov \
     -F assignment_id=hw-1 \
     -F file=@examples/main.go \
     http://localhost:8080/api/submissions
```

Ответ `201`:

```json
{
  "submission": {
    "id": "a96180fa01a31c95cf95d6fb89c26240",
    "student": "ivanov",
    "assignment_id": "hw-1",
    "artifact": {
      "id": "d64caa3ec68cede69bc8a91a321ebd58",
      "name": "main.go",
      "size": 62,
      "sha256": "c982993f…",
      "created_at": "2026-12-06T00:09:09Z"
    },
    "report_id": "ba6c75923c025f40e0b9f9e8db3655b6",
    "status": "accepted",
    "created_at": "2026-12-06T00:09:09Z"
  },
  "report": {
    "id": "ba6c75923c025f40e0b9f9e8db3655b6",
    "submission_id": "a96180fa01a31c95cf95d6fb89c26240",
    "assignment_id": "hw-1",
    "student": "ivanov",
    "status": "passed",
    "score": 0.88,
    "checks": [
      {"name": "file-size", "status": "passed", "details": "размер 62 Б"},
      {"name": "recognized-format", "status": "passed", "details": "формат .go"},
      {"name": "entry-point", "status": "passed", "details": "точка входа в main.go"},
      {"name": "build-manifest", "status": "warning", "details": "манифест сборки не найден"}
    ],
    "created_at": "2026-12-06T00:09:09Z"
  }
}
```

Ошибки:

| Статус | Когда | Тело |
|---|---|---|
| 400 | нет `student` или `assignment_id`, битая форма | `{"error": "..."}` |
| 413 | файл больше предела | `{"error": "файл больше разрешённого размера"}` |
| 422 | файл пустой | `{"error": "файл пустой"}` |
| 502 | сохранён, но анализ недоступен | `{"error": "...", "submission": {...}}` |
| 503 | сервис хранения недоступен | `{"error": "..."}` |
| 507 | хранилище заполнено | `{"error": "хранилище заполнено, попробуйте позже"}` |

## GET /api/submissions/{id}

Возвращает факт сдачи.

```sh
curl http://localhost:8080/api/submissions/a96180fa01a31c95cf95d6fb89c26240
```

## GET /api/reports/{id}

Проксирует запрос в сервис анализа.

```sh
curl http://localhost:8080/api/reports/ba6c75923c025f40e0b9f9e8db3655b6
```

## GET /api/reports/{id}/card

Отдаёт HTML-карточку отчёта: статус, оценку, проверки и данные файла.

```sh
curl -s localhost:8080/api/reports/<id>/card > card.html
open card.html
```

При ошибке приходит JSON: `404` — отчёта нет, `503` — сервис анализа
недоступен.

## GET /api/files/{id}

Отдаёт содержимое артефакта с заголовком `Content-Disposition`.

```sh
curl -OJ http://localhost:8080/api/files/d64caa3ec68cede69bc8a91a321ebd58
```

## GET /healthz

Проверка живости шлюза. Так же отвечают `store` и `analyze`.

```sh
curl http://localhost:8080/healthz
```

## Служебные API сервисов

Нужны для отладки и для шлюза.

| Сервис | Метод | Путь | Смысл |
|---|---|---|---|
| store | POST | `/files` | сохранить файл (multipart, поле `file`) |
| store | GET | `/files/{id}` | скачать файл |
| store | GET | `/files/{id}/meta` | метаданные файла |
| analyze | POST | `/builds` | проверить сдачу |
| analyze | GET | `/builds/{id}` | прочитать отчёт |

Тело `POST /builds`:

```json
{
  "submission_id": "a96180fa…",
  "assignment_id": "hw-1",
  "student": "ivanov",
  "file_id": "d64caa3e…"
}
```
