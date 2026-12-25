package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/golang-lru/v2/expirable"

	"documents/internal/domain"
	"documents/internal/dto"
)

type Users interface {
	CreateUser(ctx context.Context, login string, hash []byte) error
	GetPasswordHash(ctx context.Context, login string) ([]byte, error)
}

type Documents interface {
	CreateDocument(ctx context.Context, doc domain.Document) error
	GetDocuments(ctx context.Context, input dto.GetDocumentsInput) (*dto.GetDocumentsOutput, error)
	GetDocument(ctx context.Context, input dto.GetDocumentInput) (domain.Document, error)
	DeleteDocument(ctx context.Context, id uuid.UUID, owner string) error
}

type UseCase struct {
	users      Users
	documents  Documents
	sessions   *expirable.LRU[string, string]
	adminToken string
}

func New(users Users, documents Documents, adminToken string) *UseCase {
	return &UseCase{
		users:      users,
		documents:  documents,
		sessions:   expirable.NewLRU[string, string](10000, nil, 24*time.Hour),
		adminToken: adminToken,
	}
}
