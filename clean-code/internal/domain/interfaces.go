package domain

import "context"

// UserRepository defines the persistence contract for User entities.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id uint) (*User, error)
}

// DataRepository defines the persistence contract for Data entities.
type DataRepository interface {
	BulkCreate(ctx context.Context, items []Data) ([]Data, error)
	FindAll(ctx context.Context) ([]Data, error)
	FindByID(ctx context.Context, id uint) (*Data, error)
	BulkUpdate(ctx context.Context, items []Data) ([]Data, error)
	BulkDelete(ctx context.Context, ids []uint) (int64, error)
}

// UserUseCase defines the application business rules for user authentication.
type UserUseCase interface {
	Register(ctx context.Context, email, password string) (*User, error)
	Login(ctx context.Context, email, password string) (string, *User, error)
}

// DataUseCase defines the application business rules for Data CRUD operations.
type DataUseCase interface {
	BulkCreate(ctx context.Context, items []Data) ([]Data, error)
	GetAll(ctx context.Context) ([]Data, error)
	GetByID(ctx context.Context, id uint) (*Data, error)
	BulkUpdate(ctx context.Context, items []Data) ([]Data, error)
	BulkDelete(ctx context.Context, ids []uint) (int64, error)
}

// PasswordHasher abstracts password hashing and verification.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hashedPassword, plainPassword string) error
}

// TokenProvider abstracts authentication token generation and validation.
type TokenProvider interface {
	GenerateToken(userID uint, email string) (string, error)
	ValidateToken(tokenString string) (uint, error)
}
