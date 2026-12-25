package usecase

import (
	"context"

	"github.com/google/uuid"

	"documents/internal/domain"
)

func (u *UseCase) DeleteDocument(ctx context.Context, token string, id uuid.UUID) error {
	owner, ok := u.sessions.Get(token)
	if !ok {
		return domain.ErrUnauthorized
	}

	return u.documents.DeleteDocument(ctx, id, owner)
}
