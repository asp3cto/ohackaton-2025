package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

type Encryptor interface {
	Encrypt(plaintext string) (*EncryptedData, error)
	Decrypt(data *EncryptedData) (string, error)
}

var _ Encryptor = (*GCMEncryptor)(nil)

type GCMEncryptor struct {
	key []byte
}

const keySize = 32

var ErrInvalidHexKey = errors.New("crypto: invalid hex key")

func NewGCMEncryptor(hexKey string) (*GCMEncryptor, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, ErrInvalidHexKey
	}

	if len(key) != keySize {
		return nil, ErrInvalidHexKey
	}

	return &GCMEncryptor{key: key}, nil
}

type EncryptedData struct {
	Ciphertext []byte
	Nonce      []byte
}

func (e *GCMEncryptor) Encrypt(plaintext string) (*EncryptedData, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("crypto: create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: create gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize()) // 12 байт
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("crypto: generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)

	return &EncryptedData{
		Ciphertext: ciphertext,
		Nonce:      nonce,
	}, nil
}

func (e *GCMEncryptor) Decrypt(data *EncryptedData) (string, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("crypto: create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto: create gcm: %w", err)
	}

	plaintext, err := gcm.Open(nil, data.Nonce, data.Ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("crypto: decrypting: %w", err)
	}

	return string(plaintext), nil
}
