package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"os/user"
	"runtime"
	"strings"
)

// GenerateKey generates a key from a passphrase
func GenerateKey(passphrase string) []byte {
	hash := sha256.Sum256([]byte(passphrase))
	return hash[:]
}

// Encrypt encrypts plain text using AES
func Encrypt(plainText, passphrase string) (string, error) {
	if plainText == "" {
		return "", nil
	}

	key := GenerateKey(passphrase)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts cipher text using AES
func Decrypt(cipherText, passphrase string) (string, error) {
	if cipherText == "" {
		return "", nil
	}

	key := GenerateKey(passphrase)

	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// GetMachineKey generates a unique key based on machine ID
// This combines hostname, username, OS, and architecture to create a unique key per machine
func GetMachineKey() string {
	var components []string

	// Get hostname
	if hostname, err := os.Hostname(); err == nil {
		components = append(components, hostname)
	}

	// Get current user
	if currentUser, err := user.Current(); err == nil {
		components = append(components, currentUser.Username)
		components = append(components, currentUser.HomeDir)
	}

	// Add OS and architecture
	components = append(components, runtime.GOOS)
	components = append(components, runtime.GOARCH)

	// Combine all components
	machineID := strings.Join(components, "|")

	// If we couldn't get any info, use fallback
	if machineID == "" {
		return "gofar-secret-key-v1"
	}

	// Hash the machine ID for consistent length and security
	hash := sha256.Sum256([]byte(machineID))
	return base64.StdEncoding.EncodeToString(hash[:])
}
