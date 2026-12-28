package models

import "time"

// Lease names a job only one runtime replica may run at a time, and who holds it until when.
type Lease struct {
	Name      string    `gorm:"type:text;primaryKey;not null" json:"name"`
	HolderID  string    `gorm:"type:text;not null"            json:"holderId"`
	ExpiresAt time.Time `gorm:"type:timestamptz;not null"     json:"expiresAt"`
}

func (Lease) TableName() string {
	return "leases"
}
