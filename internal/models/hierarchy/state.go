package hierarchy

import "time"

// State represents regional division
type State struct {
	StateID        int       `db:"state_id"`
	OrganizationID int       `db:"organization_id"`
	StateCode      string    `db:"state_code"`
	StateName      string    `db:"state_name"`
	Country        string    `db:"country"`
	Timezone       string    `db:"timezone"`
	Status         string    `db:"status"`
	CreatedAt      time. Time `db:"created_at"`
	UpdatedAt      time. Time `db:"updated_at"`
}
