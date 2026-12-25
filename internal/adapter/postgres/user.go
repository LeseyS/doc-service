package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"documents/internal/domain"
)

func (p *Postgres) CreateUser(ctx context.Context, login string, hash []byte) error {
	const sql = `INSERT INTO users (login, password_hash) VALUES ($1, $2)
                  ON CONFLICT (login) DO NOTHING`

	result, err := p.pool.Exec(ctx, sql, login, hash)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrLoginTaken
	}
	return nil
}

func (p *Postgres) GetPasswordHash(ctx context.Context, login string) ([]byte, error) {
	const sql = `SELECT password_hash FROM users WHERE login = $1`

	var hash []byte
	err := p.pool.QueryRow(ctx, sql, login).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUnauthorized
	}
	if err != nil {
		return nil, fmt.Errorf("get password hash: %w", err)
	}
	return hash, nil
}
