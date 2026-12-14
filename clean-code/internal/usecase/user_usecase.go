package usecase

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"clean-code/internal/domain"
)

const minPasswordLength = 8

type userUseCase struct {
	userRepo      domain.UserRepository
	hasher        domain.PasswordHasher
	tokenProvider domain.TokenProvider
}

// NewUserUseCase creates a new domain.UserUseCase backed only by domain abstractions.
func NewUserUseCase(
	userRepo domain.UserRepository,
	hasher domain.PasswordHasher,
	tokenProvider domain.TokenProvider,
) domain.UserUseCase {
	return &userUseCase{
		userRepo:      userRepo,
		hasher:        hasher,
		tokenProvider: tokenProvider,
	}
}

// Register validates user input, hashes the password, and persists a new user.
func (uc *userUseCase) Register(ctx context.Context, email, password string) (*domain.User, error) {
	normalizedEmail, err := normalizeAndValidateEmail(email)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error())
	}

	if len(password) < minPasswordLength {
		return nil, fmt.Errorf("%w: password must be at least %d characters", domain.ErrInvalidInput, minPasswordLength)
	}

	hashedPassword, err := uc.hasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		Email:    normalizedEmail,
		Password: hashedPassword,
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login verifies user credentials and issues a signed authentication token.
func (uc *userUseCase) Login(ctx context.Context, email, password string) (string, *domain.User, error) {
	normalizedEmail, err := normalizeAndValidateEmail(email)
	if err != nil || password == "" {
		return "", nil, domain.ErrInvalidCredentials
	}

	user, err := uc.userRepo.FindByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", nil, domain.ErrInvalidCredentials
		}
		return "", nil, err
	}

	if err := uc.hasher.Compare(user.Password, password); err != nil {
		return "", nil, domain.ErrInvalidCredentials
	}

	token, err := uc.tokenProvider.GenerateToken(user.ID, user.Email)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}

	return token, user, nil
}

func normalizeAndValidateEmail(raw string) (string, error) {
	email := strings.TrimSpace(strings.ToLower(raw))
	if email == "" {
		return "", errors.New("email is required")
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", errors.New("invalid email format")
	}
	return email, nil
}
