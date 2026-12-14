package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"clean-code/internal/domain"
)

type customClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// JWTProvider implements domain.TokenProvider using HMAC-SHA256 signed JWTs.
type JWTProvider struct {
	secret     []byte
	expiration time.Duration
}

// NewJWTProvider creates a new JWTProvider.
func NewJWTProvider(secret string, expiration time.Duration) domain.TokenProvider {
	return &JWTProvider{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

// GenerateToken creates a signed HS256 JWT containing the user's ID and email.
func (p *JWTProvider) GenerateToken(userID uint, email string) (string, error) {
	now := time.Now().UTC()
	claims := customClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(p.expiration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(p.secret)
}

// ValidateToken parses and verifies a JWT string and returns the embedded userID.
func (p *JWTProvider) ValidateToken(tokenString string) (uint, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&customClaims{},
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return p.secret, nil
		},
	)
	if err != nil {
		return 0, domain.ErrInvalidToken
	}

	claims, ok := token.Claims.(*customClaims)
	if !ok || !token.Valid || claims.UserID == 0 {
		return 0, errors.Join(domain.ErrInvalidToken)
	}

	return claims.UserID, nil
}
