package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Category interface {
	Create(ctx context.Context, cat model.Category) error
	List(ctx context.Context) ([]model.Category, error)
	FindByID(ctx context.Context, id string) (model.Category, error)
	FindByName(ctx context.Context, name string) (model.Category, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
}

type category struct {
	log *slog.Logger
	db  database.Provider
}

var _ Category = (*category)(nil)

func NewCategory(log *slog.Logger, db database.Provider) Category {
	return &category{log: log, db: db}
}

func (r *category) Create(ctx context.Context, cat model.Category) error {
	const q = `INSERT INTO catalog.categories (id, name, is_active, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5);`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, q, cat.ID, cat.Name, cat.IsActive, cat.CreatedAt, cat.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrDuplicateCategory
		}
		return fmt.Errorf("create category: %w", err)
	}

	return nil
}

func (r *category) List(ctx context.Context) ([]model.Category, error) {
	const q = `SELECT id, name, is_active, created_at, updated_at FROM catalog.categories`

	rows, err := r.db.GetExecutor(ctx).Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("execute query list: %w", err)
	}
	defer rows.Close()

	var out []model.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, fmt.Errorf("read row of the list: %w", err)
		}

		out = append(out, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows of the list: %w", err)
	}

	return out, nil
}

func (r *category) FindByID(ctx context.Context, id string) (model.Category, error) {
	const q = `SELECT id, name, is_active, created_at, updated_at 
	FROM catalog.categories WHERE id = $1`

	row := r.db.GetExecutor(ctx).QueryRow(ctx, q, id)
	out, err := scanCategory(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Category{}, model.ErrCategoryNotFound
		}
		return model.Category{}, fmt.Errorf("find category by ID: %w", err)
	}

	return out, nil
}

func (r *category) FindByName(ctx context.Context, name string) (model.Category, error) {
	const q = `SELECT id, name, is_active, created_at, updated_at 
	FROM catalog.categories WHERE LOWER(name) = LOWER($1)`

	row := r.db.GetExecutor(ctx).QueryRow(ctx, q, name)
	out, err := scanCategory(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Category{}, model.ErrCategoryNotFound
		}
		return model.Category{}, fmt.Errorf("find category by name: %w", err)
	}

	return out, nil
}

func (r *category) ExistsByName(ctx context.Context, name string) (bool, error) {
	var exists bool
	const q = `SELECT EXISTS(SELECT 1 FROM catalog.categories 
	WHERE LOWER(name) = LOWER(unaccent($1)))`

	err := r.db.GetExecutor(ctx).QueryRow(ctx, q, name).Scan(&exists)

	return exists, err
}
