// Package upstream содержит общие ошибки взаимодействия сервисов.
package upstream

import "errors"

// ErrUnavailable — сервис недоступен или ответил ошибкой.
var ErrUnavailable = errors.New("сервис недоступен")

// ErrNotFound — объект не найден в сервисе.
var ErrNotFound = errors.New("объект не найден")

// ErrRejected — сервис отклонил запрос из-за данных.
var ErrRejected = errors.New("сервис отклонил запрос")

// ErrStorageFull — в сервисе хранения кончилось место.
var ErrStorageFull = errors.New("хранилище заполнено")
