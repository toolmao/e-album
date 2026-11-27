package service

import (
	qrlib "github.com/skip2/go-qrcode"
)

func GenerateQR(content string, size int) ([]byte, error) {
	return qrlib.Encode(content, qrlib.Medium, size)
}
