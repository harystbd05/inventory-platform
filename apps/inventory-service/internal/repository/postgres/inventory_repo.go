package postgres

import (
	"context"
	"errors"
	"time"

	"inventory-service/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type InventoryRepo struct {
	db *pgx.Conn
}

func NewInventoryRepo(db *pgx.Conn) *InventoryRepo { return &InventoryRepo{db: db} }

func (r *InventoryRepo) Create(ctx context.Context, inv domain.Inventory) error {
	q := `INSERT INTO inventories(id, sku, name, quantity, created_at, updated_at)
	      VALUES($1,$2,$3,$4,$5,$6)`
	_, err := r.db.Exec(ctx, q, inv.ID, inv.SKU, inv.Name, inv.Quantity, inv.CreatedAt, inv.UpdatedAt)
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrDuplicateSKU
	}
	return err
}

func (r *InventoryRepo) GetBySKU(ctx context.Context, sku string) (domain.Inventory, error) {
	q := `SELECT id, sku, name, quantity, created_at, updated_at FROM inventories WHERE sku=$1`
	row := r.db.QueryRow(ctx, q, sku)

	var inv domain.Inventory
	err := row.Scan(&inv.ID, &inv.SKU, &inv.Name, &inv.Quantity, &inv.CreatedAt, &inv.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Inventory{}, domain.ErrNotFound
	}
	return inv, err
}

func (r *InventoryRepo) List(ctx context.Context, limit, offset int) ([]domain.Inventory, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT id, sku, name, quantity, created_at, updated_at
	      FROM inventories ORDER BY updated_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Inventory, 0, limit)
	for rows.Next() {
		var inv domain.Inventory
		if err := rows.Scan(&inv.ID, &inv.SKU, &inv.Name, &inv.Quantity, &inv.CreatedAt, &inv.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (r *InventoryRepo) Update(ctx context.Context, inv domain.Inventory) error {
	q := `UPDATE inventories SET name=$1, quantity=$2, updated_at=$3 WHERE sku=$4`
	ct, err := r.db.Exec(ctx, q, inv.Name, inv.Quantity, time.Now().UTC(), inv.SKU)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *InventoryRepo) DeleteBySKU(ctx context.Context, sku string) error {
	q := `DELETE FROM inventories WHERE sku=$1`
	ct, err := r.db.Exec(ctx, q, sku)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
