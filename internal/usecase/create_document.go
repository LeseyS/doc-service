package usecase

import (
	"context"

	"documents/internal/domain"
	"documents/internal/dto"
)

func (u *UseCase) CreateDocument(ctx context.Context, input dto.CreateDocumentInput) (dto.CreateDocumentOutput, error) {
	var output dto.CreateDocumentOutput
	owner, ok := u.sessions.Get(input.Token)
	if !ok {
		return output, domain.ErrUnauthorized
	}

	doc := domain.Document{
		Owner: owner,
		DocumentInfo: domain.DocumentInfo{
			Name:   input.Name,
			MIME:   input.MIME,
			File:   input.File,
			Public: input.Public,
			Grant:  input.Grant,
		},
		JSON:    input.JSON,
		Content: input.Content,
	}
	if !doc.File {
		doc.MIME = "application/json"
	}
	if err := doc.Validate(); err != nil {
		return output, err
	}

	if err := u.documents.CreateDocument(ctx, doc); err != nil {
		return output, err
	}

	output.JSON = doc.JSON
	if doc.File {
		output.File = doc.Name
	}
	return output, nil
}
