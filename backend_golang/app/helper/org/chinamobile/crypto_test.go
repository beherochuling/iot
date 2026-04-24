package chinamobile

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"testing"
)

func TestAESBase64UtilsDecrypt(t *testing.T) {
	key := []byte("0123456789abcdef")
	plaintext := "Hello, ChinaMobile IoT!"

	encrypted := encryptForTest(plaintext, key)

	aesUtil := NewAESBase64Utils(key)
	decrypted, err := aesUtil.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("Failed to decrypt: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Expected %s, got %s", plaintext, decrypted)
	}
}

func TestDecryptAES(t *testing.T) {
	secretKey := "0123456789abcdef"
	plaintext := "Test message"

	encrypted := encryptForTest(plaintext, []byte(secretKey))

	decrypted, err := DecryptAES(encrypted, secretKey)
	if err != nil {
		t.Fatalf("Failed to decrypt: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Expected %s, got %s", plaintext, decrypted)
	}
}

func TestDecryptAESInvalidBase64(t *testing.T) {
	secretKey := "0123456789abcdef"
	invalidBase64 := "not-valid-base64!!!"

	_, err := DecryptAES(invalidBase64, secretKey)
	if err == nil {
		t.Error("Expected error for invalid base64, got nil")
	}
}

func TestDecryptAESShortCiphertext(t *testing.T) {
	secretKey := "0123456789abcdef"
	shortCiphertext := base64.StdEncoding.EncodeToString([]byte("short"))

	_, err := DecryptAES(shortCiphertext, secretKey)
	if err == nil {
		t.Error("Expected error for short ciphertext, got nil")
	}
}

func encryptForTest(plaintext string, key []byte) string {
	block, _ := aes.NewCipher(key)

	paddedText := addPKCS7Padding([]byte(plaintext), aes.BlockSize)

	ciphertext := make([]byte, len(paddedText))
	mode := cipher.NewCBCEncrypter(block, make([]byte, aes.BlockSize))
	mode.CryptBlocks(ciphertext, paddedText)

	return base64.StdEncoding.EncodeToString(ciphertext)
}

func addPKCS7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := make([]byte, padding)
	for i := range padtext {
		padtext[i] = byte(padding)
	}
	return append(data, padtext...)
}

func TestRemovePKCS7Padding(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []byte
	}{
		{
			name:     "Valid padding",
			input:    []byte("hello\x03\x03\x03"),
			expected: []byte("hello"),
		},
		{
			name:     "Full block padding",
			input:    append([]byte("test"), bytes(16, 16)...),
			expected: []byte("test"),
		},
		{
			name:     "No padding",
			input:    []byte("noPadding"),
			expected: []byte("noPadding"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := removePKCS7Padding(tt.input)
			if string(result) != string(tt.expected) {
				t.Errorf("Expected %s, got %s", string(tt.expected), string(result))
			}
		})
	}
}

func bytes(value byte, count int) []byte {
	result := make([]byte, count)
	for i := range result {
		result[i] = value
	}
	return result
}

