package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/hierarchy"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StateRepository handles state database operations
type StateRepository struct {
	pool *pgxpool.Pool
}

// NewStateRepository creates a new state repository
func NewStateRepository(pool *pgxpool.Pool) *StateRepository {
	return &StateRepository{pool: pool}
}

// GetByID fetches state by ID
func (r *StateRepository) GetByID(ctx context.Context, stateID int) (*hierarchy.State, error) {
	state := &hierarchy. State{}

	sql := `
SELECT state_id, organization_id, state_code, state_name, country, timezone,
       status, created_at, updated_at
FROM states WHERE state_id = $1
`

	err := r.pool.QueryRow(ctx, sql, stateID).Scan(
		&state.StateID, &state.OrganizationID, &state.StateCode, &state.StateName,
		&state.Country, &state.Timezone, &state.Status, &state.CreatedAt, &state.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return state, nil
}
