// Package config проверяет параметры запуска сервисов.
package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Check возвращает первую ошибку из списка проверок.
func Check(checks ...error) error {
	for _, err := range checks {
		if err != nil {
			return err
		}
	}
	return nil
}

// Addr проверяет адрес вида host:port.
func Addr(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("адрес не задан")
	}
	_, port, err := net.SplitHostPort(value)
	if err != nil {
		return fmt.Errorf("адрес %q: нужен вид host:port", value)
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 0 || number > 65535 {
		return fmt.Errorf("адрес %q: порт %q вне диапазона 0..65535", value, port)
	}
	return nil
}

// LimitMB проверяет предел размера файла.
func LimitMB(value int64) error {
	if value <= 0 {
		return fmt.Errorf("предел размера файла должен быть больше нуля, получено %d", value)
	}
	return nil
}

// TotalMB проверяет общий предел хранилища.
func TotalMB(value int64) error {
	if value <= 0 {
		return fmt.Errorf("общий предел хранилища должен быть больше нуля, получено %d", value)
	}
	return nil
}

// Timeout проверяет таймаут вызовов между сервисами.
func Timeout(value time.Duration) error {
	if value <= 0 {
		return fmt.Errorf("таймаут должен быть больше нуля, получено %s", value)
	}
	return nil
}

// URL проверяет адрес сервиса: нужна схема http или https и хост.
func URL(name, value string) error {
	parsed, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("%s %q: %v", name, value, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%s %q: нужна схема http или https", name, value)
	}
	if parsed.Host == "" {
		return fmt.Errorf("%s %q: не указан хост", name, value)
	}
	return nil
}
