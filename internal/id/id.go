// Package id создаёт идентификаторы объектов.
package id

import (
	"crypto/rand"
	"encoding/hex"
)

// New возвращает 16 случайных байт в шестнадцатеричном виде.
func New() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic("нет источника случайных чисел: " + err.Error())
	}
	return hex.EncodeToString(raw[:])
}
