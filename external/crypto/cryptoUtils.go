package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"

)

type CryptoService interface {
	AES128Encrypt(hexEncryptionKey, plainText string) (string, error)
	AES128Decrypt(encryptedText string) (string, error)
}

type cryptoService struct{}

func NewCryptoService() *cryptoService {
	return &cryptoService{}
}

func (c *cryptoService) AES128Encrypt(hexEncryptionKey, plainText string) (string, error) {

	iv := make([]byte, aes.BlockSize)

	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", errors.New("failed to generate IV")
	}

	encryptionKey, err := hex.DecodeString(hexEncryptionKey)
	if err != nil {
		return "", errors.New("failed to decode hexadecimal encryption key")
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", errors.New("failed to create cipher")
	}

	blockMode := cipher.NewCBCEncrypter(block, iv)

	paddedPlainText := c.pad([]byte(plainText), block.BlockSize())

	cipherText := make([]byte, len(paddedPlainText))
	blockMode.CryptBlocks(cipherText, paddedPlainText)

	encryptedWithIV := append(iv, cipherText...)

	return base64.StdEncoding.EncodeToString(encryptedWithIV), nil
}

func (c *cryptoService) pad(src []byte, blockSize int) []byte {

	padding := blockSize - len(src)%blockSize

	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(src, padText...)
}

func (c *cryptoService) AES128Decrypt(decryptionKey, encryptedText string) (string, error) {

	if encryptedText == "" {
		return "", errors.New("bank response encrypted body is empty")
	}

	decodeCipherText, err := base64.StdEncoding.DecodeString(encryptedText)
	if err != nil {
		return "", errors.New("failed to decode base64 cipherText")
	}

	if len(decodeCipherText) < aes.BlockSize {
		return "", errors.New("cipherText too short to contain IV")
	}

	iv := decodeCipherText[:aes.BlockSize]
	cipherText := decodeCipherText[aes.BlockSize:]

	if len(cipherText) == 0 {
		return "", errors.New("ciphertext is not a multiple of the block size")
	}

	key, err := hex.DecodeString(decryptionKey)
	if err != nil {
		return "", errors.New("failed to decode key")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", errors.New("failed to create cipher")
	}

	mode := cipher.NewCBCDecrypter(block, iv)

	decrypted := make([]byte, len(cipherText))
	mode.CryptBlocks(decrypted, cipherText)

	plainText, err := c.unPadPKCS7(decrypted, aes.BlockSize)
	if err != nil {
		return "", err
	}

	return string(plainText), nil
}

func (c *cryptoService) unPadPKCS7(src []byte, blockSize int) ([]byte, error) {

	if len(src) == 0 || len(src)%blockSize != 0 {
		return nil, errors.New("invalid padded data")
	}

	padding := int(src[len(src)-1])
	if padding < 1 || padding > blockSize {
		return nil, errors.New("invalid padding size")
	}

	for i := 0; i < padding; i++ {
		if src[len(src)-1-i] != byte(padding) {
			return nil, errors.New("invalid padding")
		}
	}

	return src[:len(src)-padding], nil
}
