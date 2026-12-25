package usecase

import (
	"context"

	"documents/internal/domain"
	"documents/internal/dto"
)

func (u *UseCase) GetDocument(ctx context.Context, token string, input dto.GetDocumentInput) (domain.Document, error) {
	login, ok := u.sessions.Get(token)
	if !ok {
		return domain.Document{}, domain.ErrUnauthorized
	}

	doc, err := u.documents.GetDocument(ctx, input)
	if err != nil {
		return domain.Document{}, err
	}

	if !doc.CanRead(login) {
		return domain.Document{}, domain.ErrForbidden
	}

	return doc, nil
}
