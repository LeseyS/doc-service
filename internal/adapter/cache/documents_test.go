package cache

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"documents/internal/domain"
	"documents/internal/dto"
)

type store struct {
	reads int
	lists int
}

func (s *store) GetDocument(_ context.Context, input dto.GetDocumentInput) (domain.Document, error) {
	s.reads++
	doc := domain.Document{DocumentInfo: domain.DocumentInfo{File: true}, FileSize: 3}
	if !input.SkipFileContent {
		doc.Content = []byte("abc")
	}
	return doc, nil
}

func (s *store) GetDocuments(context.Context, dto.GetDocumentsInput) (*dto.GetDocumentsOutput, error) {
	s.lists++
	return &dto.GetDocumentsOutput{}, nil
}

func (s *store) CreateDocument(context.Context, domain.Document) error {
	return nil
}

func (s *store) DeleteDocument(context.Context, uuid.UUID, string) error {
	return nil
}

func TestSelectiveInvalidation(t *testing.T) {
	ctx := t.Context()
	db := &store{}
	c := New(db)
	id := uuid.New()
	otherID := uuid.New()
	readAll := func() {
		t.Helper()
		for _, input := range []dto.GetDocumentsInput{
			{Owner: "alice", Viewer: "alice"},
			{Owner: "alice", Viewer: "bob"},
			{Owner: "bob", Viewer: "bob"},
		} {
			_, err := c.GetDocuments(ctx, input)
			require.NoError(t, err)
		}
		for _, key := range []uuid.UUID{id, otherID} {
			_, err := c.GetDocument(ctx, dto.GetDocumentInput{ID: key})
			require.NoError(t, err)
		}
	}

	readAll()
	readAll()
	require.Equal(t, 3, db.lists)
	require.Equal(t, 2, db.reads)

	require.NoError(t, c.CreateDocument(ctx, domain.Document{Owner: "alice"}))
	readAll()
	require.Equal(t, 5, db.lists)
	require.Equal(t, 2, db.reads)

	require.NoError(t, c.DeleteDocument(ctx, id, "bob"))
	readAll()
	require.Equal(t, 6, db.lists)
	require.Equal(t, 3, db.reads)
}

func TestFileHeadersCache(t *testing.T) {
	ctx := t.Context()
	db := &store{}
	c := New(db)
	id := uuid.New()
	head := dto.GetDocumentInput{ID: id, SkipFileContent: true}

	for range 2 {
		doc, err := c.GetDocument(ctx, head)
		require.NoError(t, err)
		require.Equal(t, 3, doc.FileSize)
		require.Nil(t, doc.Content)
	}
	require.Equal(t, 1, db.reads)

	doc, err := c.GetDocument(ctx, dto.GetDocumentInput{ID: id})
	require.NoError(t, err)
	require.Equal(t, []byte("abc"), doc.Content)
	require.Equal(t, 2, db.reads)

	require.NoError(t, c.DeleteDocument(ctx, id, "alice"))
	_, err = c.GetDocument(ctx, head)
	require.NoError(t, err)
	require.Equal(t, 3, db.reads)
}
