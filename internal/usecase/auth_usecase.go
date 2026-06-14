package usecase

import (
	"context"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/domain"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/pkg/jwt"
)

// AuthResult is returned to the caller after a successful login.
type AuthResult struct {
	AccessToken string
	ExpiresAt   time.Time
	Role        string
	FullName    string
}

type AuthUsecase struct {
	users domain.UserRepository
	jwt   *jwt.Manager
}

func NewAuthUsecase(users domain.UserRepository, manager *jwt.Manager) *AuthUsecase {
	return &AuthUsecase{users: users, jwt: manager}
}

func (u *AuthUsecase) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	user, err := u.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, domain.ErrInvalidCredentials
	}

	token, expiresAt, err := u.jwt.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	return &AuthResult{AccessToken: token, ExpiresAt: expiresAt, Role: user.Role, FullName: user.FullName}, nil
}
