package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"documents/internal/domain"
	"documents/internal/dto"
)

func (p *Postgres) CreateDocument(ctx context.Context, doc domain.Document) error {
	const sql = `INSERT INTO documents (owner, name, mime, public, grants, payload, content)
		SELECT $1, $2, $3, $4, COALESCE($5::text[], '{}'), $6, $7
		WHERE NOT EXISTS (
			SELECT 1
			FROM unnest($5::text[]) AS recipient(login)
			LEFT JOIN users ON users.login = recipient.login
			WHERE users.login IS NULL
		)`

	result, err := p.pool.Exec(ctx, sql, doc.Owner, doc.Name, doc.MIME, doc.Public, doc.Grant, doc.JSON, doc.Content)
	if err != nil {
		return fmt.Errorf("create document: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrUnknownRecipient
	}
	return nil
}

func (p *Postgres) GetDocument(ctx context.Context, input dto.GetDocumentInput) (domain.Document, error) {
	const sql = `SELECT owner, name, mime, public, grants,
			content IS NOT NULL, COALESCE(octet_length(content), 0),
			CASE WHEN content IS NULL OR NOT $2 THEN payload END,
			CASE WHEN NOT $2 THEN content END
		FROM documents WHERE id = $1`

	var doc domain.Document
	err := p.pool.QueryRow(ctx, sql, input.ID, input.SkipFileContent).Scan(
		&doc.Owner, &doc.Name, &doc.MIME, &doc.Public, &doc.Grant,
		&doc.File, &doc.FileSize, &doc.JSON, &doc.Content,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return doc, domain.ErrNotFound
	}
	if err != nil {
		return doc, fmt.Errorf("get document: %w", err)
	}
	doc.ID = input.ID
	return doc, nil
}

func (p *Postgres) DeleteDocument(ctx context.Context, id uuid.UUID, owner string) error {
	const sql = `DELETE FROM documents WHERE id = $1 AND owner = $2`

	result, err := p.pool.Exec(ctx, sql, id, owner)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrForbidden
	}
	return nil
}
