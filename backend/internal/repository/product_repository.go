package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cyberguard/internal/model"
)

var ErrNotFound = errors.New("product tidak ditemukan")

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, p *model.Product) error {
	const query = `INSERT INTO products (name, price, stock) VALUES (?, ?, ?)`

	res, err := r.db.ExecContext(ctx, query, p.Name, p.Price, p.Stock)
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

func (r *ProductRepository) List(ctx context.Context) ([]model.Product, error) {
	const query = `SELECT id, name, price, stock, created_at, updated_at FROM products ORDER BY id DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query list products: %w", err)
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi product: %w", err)
	}

	return products, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	var p model.Product
	if err := r.getByID(ctx, &p, id); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *model.Product) error {
	const query = `UPDATE products SET name = ?, price = ?, stock = ? WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query, p.Name, p.Price, p.Stock, p.ID)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ambil rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return r.getByID(ctx, p, p.ID)
}

func (r *ProductRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM products WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ambil rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *ProductRepository) getByID(ctx context.Context, p *model.Product, id int64) error {
	const query = `SELECT id, name, price, stock, created_at, updated_at FROM products WHERE id = ?`

	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("query product by id: %w", err)
	}

	return nil
}
