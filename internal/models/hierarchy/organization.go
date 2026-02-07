package hierarchy

import "time"

// Organization represents root-level tenant/organization
type Organization struct {
	OrganizationID   int       `db:"organization_id"`
	OrganizationCode string    `db:"organization_code"`
	OrganizationName string    `db:"organization_name"`
	Industry         string    `db:"industry"`
	ContactPerson    string    `db:"contact_person"`
	ContactEmail     string    `db:"contact_email"`
	ContactPhone     string    `db:"contact_phone"`
	Status           string    `db:"status"`
	CreatedAt        time. Time `db:"created_at"`
	UpdatedAt        time. Time `db:"updated_at"`
}