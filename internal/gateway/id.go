package gateway

import (
	"crypto/rand"
	"encoding/hex"
)

// newID возвращает 16 случайных байт в шестнадцатеричном виде.
func newID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic("нет источника случайных чисел: " + err.Error())
	}
	return hex.EncodeToString(raw[:])
}
