package utils

import "strings"

const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func EncodeBase62(n int64, length int) string {
	base := int64(len(base62Chars))
	var buf strings.Builder
	buf.Grow(length)

	for i := 0; i < length; i++ {
		buf.WriteByte(base62Chars[n%base])
		n /= base
	}

	runes := []byte(buf.String())
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}
