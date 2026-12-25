package cache

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/hashicorp/golang-lru/v2/expirable"

	"documents/internal/domain"
	"documents/internal/dto"
	"documents/internal/usecase"
)

type Documents struct {
	mu sync.RWMutex

	store       usecase.Documents
	docs        *expirable.LRU[uuid.UUID, domain.Document]
	fileHeaders *expirable.LRU[uuid.UUID, domain.Document]
	lists       *expirable.LRU[dto.GetDocumentsInput, *dto.GetDocumentsOutput]
}

func New(store usecase.Documents) *Documents {
	return &Documents{
		store:       store,
		docs:        expirable.NewLRU[uuid.UUID, domain.Document](32, nil, 0),
		fileHeaders: expirable.NewLRU[uuid.UUID, domain.Document](128, nil, 0),
		lists:       expirable.NewLRU[dto.GetDocumentsInput, *dto.GetDocumentsOutput](128, nil, 0),
	}
}

func (c *Documents) GetDocument(ctx context.Context, input dto.GetDocumentInput) (domain.Document, error) {
	if doc, ok := c.docs.Get(input.ID); ok {
		return doc, nil
	}
	if input.SkipFileContent {
		if doc, ok := c.fileHeaders.Get(input.ID); ok {
			return doc, nil
		}
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	doc, err := c.store.GetDocument(ctx, input)
	if err != nil {
		return domain.Document{}, err
	}
	if input.SkipFileContent && doc.File {
		c.fileHeaders.Add(input.ID, doc)
	} else {
		c.docs.Add(input.ID, doc)
	}
	return doc, nil
}

func (c *Documents) GetDocuments(ctx context.Context, input dto.GetDocumentsInput) (*dto.GetDocumentsOutput, error) {
	if docs, ok := c.lists.Get(input); ok {
		return docs, nil
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	docs, err := c.store.GetDocuments(ctx, input)
	if err == nil {
		c.lists.Add(input, docs)
	}
	return docs, err
}

func (c *Documents) CreateDocument(ctx context.Context, doc domain.Document) error {
	if err := c.store.CreateDocument(ctx, doc); err != nil {
		return err
	}
	c.invalidate(doc.Owner, uuid.Nil)
	return nil
}

func (c *Documents) DeleteDocument(ctx context.Context, id uuid.UUID, owner string) error {
	if err := c.store.DeleteDocument(ctx, id, owner); err != nil {
		return err
	}
	c.invalidate(owner, id)
	return nil
}

func (c *Documents) invalidate(owner string, id uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if id != uuid.Nil {
		c.docs.Remove(id)
		c.fileHeaders.Remove(id)
	}
	for _, key := range c.lists.Keys() {
		if key.Owner == owner {
			c.lists.Remove(key)
		}
	}
}
