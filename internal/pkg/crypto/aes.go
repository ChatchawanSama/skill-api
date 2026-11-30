package encryptor

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
)

type Encryptor interface {
	Encrypt(plain string) (string, error)
	Decrypt(enc string) (string, error)
}

type aesCipher struct {
	gcm cipher.AEAD
}

func NewAES(key []byte) (*aesCipher, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &aesCipher{gcm}, nil
}

func (c *aesCipher) Encrypt(plain string) (string, error) {
	nonce := make([]byte, c.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := c.gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

func (c *aesCipher) Decrypt(enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	n := c.gcm.NonceSize()
	if len(raw) < n {
		return "", errors.New("ciphertext to short")
	}
	plain, err := c.gcm.Open(nil, raw[:n], raw[n:], nil)
	return string(plain), err
}
