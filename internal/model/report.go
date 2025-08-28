package model

import (
	"time"

	"gorm.io/datatypes"
)

// CheckResult represents a single system check (from the agent)
type CheckResult struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// MachineReport represents the latest status of a machine
type MachineReport struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	MachineID   string         `gorm:"uniqueIndex;not null" json:"machine_id"`
	OS          string         `json:"os"`
	LastCheckIn time.Time      `json:"last_check_in"`
	Checks      datatypes.JSON `json:"checks"` // stored as JSON blob
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
