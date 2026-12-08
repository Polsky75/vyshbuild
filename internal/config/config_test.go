package config_test

import (
	"testing"
	"time"

	"github.com/Polsky75/vyshbuild/internal/config"
)

func TestAddr(t *testing.T) {
	cases := map[string]bool{
		":8080":           true,
		"127.0.0.1:8080":  true,
		"localhost:5555":  true,
		"[::1]:8080":      true,
		"":                false,
		"8080":            false,
		"localhost":       false,
		"127.0.0.1:abc":   false,
		"127.0.0.1:70000": false,
	}
	for value, wantOK := range cases {
		err := config.Addr(value)
		if wantOK && err != nil {
			t.Errorf("Addr(%q) = %v, ожидался успех", value, err)
		}
		if !wantOK && err == nil {
			t.Errorf("Addr(%q) прошёл, ожидалась ошибка", value)
		}
	}
}

func TestLimitMB(t *testing.T) {
	if err := config.LimitMB(20); err != nil {
		t.Errorf("LimitMB(20) = %v", err)
	}
	for _, value := range []int64{0, -1} {
		if err := config.LimitMB(value); err == nil {
			t.Errorf("LimitMB(%d) прошёл, ожидалась ошибка", value)
		}
	}
}

func TestTimeout(t *testing.T) {
	if err := config.Timeout(5 * time.Second); err != nil {
		t.Errorf("Timeout(5s) = %v", err)
	}
	for _, value := range []time.Duration{0, -time.Second} {
		if err := config.Timeout(value); err == nil {
			t.Errorf("Timeout(%s) прошёл, ожидалась ошибка", value)
		}
	}
}

func TestURL(t *testing.T) {
	cases := map[string]bool{
		"http://127.0.0.1:8081": true,
		"https://store:8081":    true,
		"http://store:8081/":    true,
		"":                      false,
		"store:8081":            false,
		"ftp://store":           false,
		"http://":               false,
	}
	for value, wantOK := range cases {
		err := config.URL("store-url", value)
		if wantOK && err != nil {
			t.Errorf("URL(%q) = %v, ожидался успех", value, err)
		}
		if !wantOK && err == nil {
			t.Errorf("URL(%q) прошёл, ожидалась ошибка", value)
		}
	}
}

func TestCheckReturnsFirstError(t *testing.T) {
	err := config.Check(nil, config.LimitMB(0), config.Addr(":8080"))
	if err == nil {
		t.Fatal("Check не вернул ошибку")
	}
	if err := config.Check(nil, config.Addr(":8080")); err != nil {
		t.Errorf("Check(nil, корректный адрес) = %v", err)
	}
}

func TestTotalMB(t *testing.T) {
	if err := config.TotalMB(100); err != nil {
		t.Errorf("TotalMB(100) = %v", err)
	}
	for _, value := range []int64{0, -1} {
		if err := config.TotalMB(value); err == nil {
			t.Errorf("TotalMB(%d) прошёл, ожидалась ошибка", value)
		}
	}
}
