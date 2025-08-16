package random

import (
	rand2 "math/rand"
	"time"
)

func NewRandomAlias(size int) string {
	rand := rand2.New(rand2.NewSource(time.Now().UnixNano()))

	symbol := []rune("ZYXWVUTSRQPONMLKJIHGFEDCBAabcdefghijklmnopqrstuvwxyz1234567890")

	alias := make([]rune, size)

	for i := range alias {
		alias[i] = symbol[rand.Intn(len(symbol))]
	}

	return string(alias)
}
