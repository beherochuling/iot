package chinamobile

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

type AESBase64Utils struct {
	key []byte
}

func NewAESBase64Utils(key []byte) *AESBase64Utils {
	return &AESBase64Utils{
		key: key,
	}
}

func (a *AESBase64Utils) Decrypt(encryptedData string) (string, error) {
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	decodedValue, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	if len(decodedValue) < aes.BlockSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	mode := cipher.NewCBCDecrypter(block, make([]byte, aes.BlockSize))
	decValue := make([]byte, len(decodedValue))
	mode.CryptBlocks(decValue, decodedValue)

	decValue = removePKCS7Padding(decValue)
	return string(decValue), nil
}

func DecryptAES(encryptedData, secretKey string) (string, error) {
	aesUtil := NewAESBase64Utils([]byte(secretKey))
	return aesUtil.Decrypt(encryptedData)
}

func removePKCS7Padding(data []byte) []byte {
	length := len(data)
	if length == 0 {
		return data
	}
	padding := int(data[length-1])
	if padding > length || padding > aes.BlockSize {
		return data
	}
	for i := 0; i < padding; i++ {
		if data[length-1-i] != byte(padding) {
			return data
		}
	}
	return data[:length-padding]
}


