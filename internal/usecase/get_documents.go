package usecase

import (
	"context"

	"documents/internal/domain"
	"documents/internal/dto"
)

func (u *UseCase) GetDocuments(ctx context.Context, token string, input dto.GetDocumentsInput) (*dto.GetDocumentsOutput, error) {
	login, ok := u.sessions.Get(token)
	if !ok {
		return nil, domain.ErrUnauthorized
	}

	input.Viewer = login
	if input.Owner == "" {
		input.Owner = login
	}
	if input.Limit < 1 || input.Limit > 1000 || (input.Key == "") != (input.Value == "") {
		return nil, domain.ErrInvalidInput
	}

	return u.documents.GetDocuments(ctx, input)
}
