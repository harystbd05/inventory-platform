package postgres

import (
	"context"

	"audit-service/internal/domain"

	"github.com/jackc/pgx/v5"
)

type AuditRepository struct {
	db *pgx.Conn
}

func NewAuditRepository(db *pgx.Conn) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Insert(
	ctx context.Context,
	log domain.AuditLog,
) error {

	q := `
		INSERT INTO inventory_audit_logs
		(id, event_type, sku, payload, occurred_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(
		ctx,
		q,
		log.ID,
		log.EventType,
		log.SKU,
		log.Payload,
		log.OccurredAt,
	)

	return err
}
