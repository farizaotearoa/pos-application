package product

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) InsertProduct(ctx context.Context, product *Product) error {
	query := `
		INSERT INTO products (name, description, price, created_by) 
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	return r.db.QueryRow(
		ctx,
		query,
		product.Name,
		product.Description,
		product.Price,
		product.CreatedBy,
	).Scan(
		&product.ID,
	)
}

func (r *Repository) UpdateProduct(ctx context.Context, req UpdateProductRequest) error {
	var set []string
	var args []any
	i := 1

	if req.Name != nil {
		set = append(set, fmt.Sprintf("name = $%d", i))
		args = append(args, *req.Name)
		i++
	}

	if req.Description != nil {
		set = append(set, fmt.Sprintf("description = $%d", i))
		args = append(args, *req.Description)
		i++
	}

	if req.Price != nil {
		set = append(set, fmt.Sprintf("price = $%d", i))
		args = append(args, *req.Price)
		i++
	}

	set = append(set, "updated_at = NOW()")
	set = append(set, fmt.Sprintf("updated_by = $%d", i))
	args = append(args, "SYSTEM")
	i++

	query := fmt.Sprintf(`
		UPDATE products
		SET %s
		WHERE id = $%d
	`, strings.Join(set, ", "), i)

	args = append(args, req.ID)

	cmd, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return errors.New("product not found")
	}

	return nil
}

func (r *Repository) DeleteProduct(ctx context.Context, id int64) error {
	query := `
		UPDATE products
		SET
			deleted = true,
			updated_at = NOW()
		WHERE id = $1
		  AND deleted = false
	`

	cmd, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return errors.New("product not found")
	}

	return nil
}

func (r *Repository) FindProducts(
	ctx context.Context,
	limit int,
	offset int,
	order string,
) ([]Product, error) {

	query := fmt.Sprintf(`
		SELECT
			id, name, description, price,
			deleted,
			created_at, created_by,
			updated_at, updated_by
		FROM products
		WHERE deleted = false
		ORDER BY created_at %s
		LIMIT $1 OFFSET $2
	`, order)

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product
		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Description,
			&p.Price,
			&p.Deleted,
			&p.CreatedAt,
			&p.CreatedBy,
			&p.UpdatedAt,
			&p.UpdatedBy,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}

func (r *Repository) CountProducts(ctx context.Context) (int64, error) {
	var total int64

	query := `
		SELECT COUNT(*)
		FROM products
		WHERE deleted = false
	`

	err := r.db.QueryRow(ctx, query).Scan(&total)
	return total, err
}
