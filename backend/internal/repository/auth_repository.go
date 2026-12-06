package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cyberguard/internal/model"
)

type AuthRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) Register(ctx context.Context, p *model.User) error {
	const query = `INSERT INTO users (username, password) VALUES (?, ?)`

	res, err := r.db.ExecContext(ctx, query, p.Username, p.Password)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("ambil last insert id: %w", err)
	}

	p.ID = id
	return r.getByID(ctx, p, id)
}

func (r *AuthRepository) Login(ctx context.Context, p *model.User) error {
	return errors.New("legacy login is unavailable")
}

func (r *AuthRepository) getByID(ctx context.Context, p *model.User, id int64) error {
	const query = `SELECT id, username, password, role, created_at, updated_at FROM users WHERE id = ?`

	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&p.ID, &p.Username, &p.Password, &p.Role, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("query product by id: %w", err)
	}

	return nil
}
