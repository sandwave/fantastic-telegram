package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type OutboxRepository struct {
	db *sql.DB
}

func NewOutboxRepo(db *sql.DB) *OutboxRepository {
	return &OutboxRepository{db: db}
}

// AddEvent writes to the outbox inside the same transaction as the order insert.
// This is the core of the transactional outbox pattern — if the tx rolls back, the event disappears too.
// aggregateID here is the order ID so the consumer knows which order triggered the event.
func (r *OutboxRepository) AddEvent(ctx context.Context, tx *sql.Tx, aggregateID uuid.UUID, eventType string, payload []byte) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO outbox_events (event_id, aggregate_type, aggregate_id, event_type, payload)
		VALUES (gen_random_uuid(), 'Order', $1, $2, $3)
	`, aggregateID, eventType, payload)
	return err
}
