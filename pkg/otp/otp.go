package otp

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

// Generate generates a random OTP code
func Generate(length int) (string, error) {
	if length <= 0 {
		length = 6
	}

	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(length)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}

	format := fmt.Sprintf("%%0%dd", length)
	return fmt.Sprintf(format, n), nil
}

// OTPManager manages OTP codes with expiration
type OTPManager struct {
	store map[string]*OTPData
}

type OTPData struct {
	Code      string
	ExpiresAt time.Time
}

func NewOTPManager() *OTPManager {
	return &OTPManager{
		store: make(map[string]*OTPData),
	}
}

// Set stores an OTP code with expiration
func (m *OTPManager) Set(key, code string, duration time.Duration) {
	m.store[key] = &OTPData{
		Code:      code,
		ExpiresAt: time.Now().Add(duration),
	}
}

// Verify checks if the OTP code is valid
func (m *OTPManager) Verify(key, code string) bool {
	data, exists := m.store[key]
	if !exists {
		return false
	}

	if time.Now().After(data.ExpiresAt) {
		delete(m.store, key)
		return false
	}

	if data.Code != code {
		return false
	}

	delete(m.store, key)
	return true
}

// Cleanup removes expired OTP codes
func (m *OTPManager) Cleanup() {
	now := time.Now()
	for key, data := range m.store {
		if now.After(data.ExpiresAt) {
			delete(m.store, key)
		}
	}
}
