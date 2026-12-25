package usecase

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"documents/internal/domain"
	"documents/internal/dto"
)

func (u *UseCase) Register(ctx context.Context, input dto.Credentials) error {
	if input.Token == "" || subtle.ConstantTimeCompare([]byte(input.Token), []byte(u.adminToken)) != 1 {
		return domain.ErrUnauthorized
	}

	if err := domain.ValidateUser(input.Login, input.Password); err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("bcrypt.GenerateFromPassword: %w", err)
	}

	return u.users.CreateUser(ctx, input.Login, hash)
}

func (u *UseCase) Auth(ctx context.Context, input dto.Credentials) (string, error) {
	if input.Login == "" || input.Password == "" {
		return "", domain.ErrInvalidInput
	}

	hash, err := u.users.GetPasswordHash(ctx, input.Login)
	if err != nil {
		return "", err
	}

	if len(input.Password) > 72 || bcrypt.CompareHashAndPassword(hash, []byte(input.Password)) != nil {
		return "", domain.ErrUnauthorized
	}

	token := rand.Text()
	u.sessions.Add(token, input.Login)
	return token, nil
}

func (u *UseCase) Logout(token string) error {
	if !u.sessions.Remove(token) {
		return domain.ErrUnauthorized
	}
	return nil
}
