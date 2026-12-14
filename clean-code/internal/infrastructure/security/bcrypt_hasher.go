package security

import (
	"golang.org/x/crypto/bcrypt"

	"clean-code/internal/domain"
)

// BcryptHasher implements domain.PasswordHasher using golang.org/x/crypto/bcrypt.
type BcryptHasher struct {
	cost int
}

// NewBcryptHasher returns a BcryptHasher configured with bcrypt.DefaultCost.
func NewBcryptHasher() domain.PasswordHasher {
	return &BcryptHasher{cost: bcrypt.DefaultCost}
}

// Hash generates a bcrypt hash from a plain-text password.
func (h *BcryptHasher) Hash(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// Compare checks whether plainPassword matches hashedPassword.
func (h *BcryptHasher) Compare(hashedPassword, plainPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
}
