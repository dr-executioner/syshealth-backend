package store

import (
	"encoding/json"
	"errors"
	"syshealth-backend/internal/model"
	"time"

	"gorm.io/gorm"
)

func UpsertReport(machineID, os string, timestamp time.Time, checks []model.CheckResult) error {
	if DB == nil {
		return errors.New("database not initialized")
	}

	// Marshal checks into JSON
	checksJSON, err := json.Marshal(checks)
	if err != nil {
		return err
	}

	// Try to find existing record
	var report model.MachineReport
	result := DB.Where("machine_id = ?", machineID).First(&report)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// Create new record
		report = model.MachineReport{
			MachineID:   machineID,
			OS:          os,
			LastCheckIn: timestamp,
			Checks:      checksJSON,
		}
		return DB.Create(&report).Error
	}

	// Update existing record
	report.OS = os
	report.LastCheckIn = timestamp
	report.Checks = checksJSON

	return DB.Save(&report).Error
}

// ListMachines returns all latest machine reports
func ListMachines() ([]model.MachineReport, error) {
	if DB == nil {
		return nil, errors.New("database not initialized")
	}

	var reports []model.MachineReport
	if err := DB.Find(&reports).Error; err != nil {
		return nil, err
	}

	return reports, nil
}

// GetMachine returns a single machine report by ID
func GetMachine(machineID string) (*model.MachineReport, error) {
	if DB == nil {
		return nil, errors.New("database not initialized")
	}

	var report model.MachineReport
	if err := DB.Where("machine_id = ?", machineID).First(&report).Error; err != nil {
		return nil, err
	}

	return &report, nil
}
