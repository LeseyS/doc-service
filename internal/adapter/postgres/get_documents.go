package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"documents/internal/domain"
	"documents/internal/dto"
)

const created = "to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS')"

var filters = map[string]string{
	"id":      "id::text = $4",
	"name":    "name = $4",
	"mime":    "mime = $4",
	"file":    "(content IS NOT NULL)::text = $4",
	"public":  "public::text = $4",
	"created": created + " = $4",
	"grant":   "$4 = ANY(grants)",
}

func (p *Postgres) GetDocuments(ctx context.Context, input dto.GetDocumentsInput) (*dto.GetDocumentsOutput, error) {
	sql := `SELECT id, name, mime, content IS NOT NULL, public, ` + created + `, grants
              FROM documents
             WHERE owner = $1 AND (owner = $2 OR public OR $2 = ANY(grants))`

	args := []any{input.Owner, input.Viewer, input.Limit}
	if input.Key != "" {
		filter, ok := filters[input.Key]
		if !ok {
			return nil, domain.ErrInvalidInput
		}
		sql += " AND " + filter
		args = append(args, input.Value)
	}
	sql += " ORDER BY name, created_at, id LIMIT $3"

	rows, err := p.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("get documents: %w", err)
	}

	var doc domain.DocumentInfo
	fields := []any{&doc.ID, &doc.Name, &doc.MIME, &doc.File, &doc.Public, &doc.Created, &doc.Grant}
	docs := make([]domain.DocumentInfo, 0, input.Limit)
	_, err = pgx.ForEachRow(rows, fields, func() error {
		docs = append(docs, doc)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read documents: %w", err)
	}

	return dto.NewGetDocumentsOutput(docs), nil
}
