package models

import (
	"time"

	"gorm.io/gorm"
)

type Aircraft struct {
    BaseModel
    OwnershipID       uint      `json:"ownership_id"`
    AircraftModelID   uint      `json:"aircraft_model_id"`
    RegistrationNo    string    `json:"registration_no"`
    SerialNo          string    `json:"serial_no"`
    YearManufacture   int       `json:"year_manufacture"`
    Status            string    `json:"status"`
    DeletedAt         gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Ownership      Ownership              `json:"ownership" gorm:"foreignKey:OwnershipID"`
    Model          AircraftModel          `json:"model" gorm:"foreignKey:AircraftModelID"`
    Transactions   []AircraftTransaction  `json:"transactions" gorm:"foreignKey:AircraftID"`
    Schedules      []MemberSchedule       `json:"schedules" gorm:"foreignKey:AircraftID"`
    Fees           []AircraftFee          `json:"fees" gorm:"foreignKey:AircraftID"`
}

func (Aircraft) TableName() string {
    return "aircraft"
}

type AircraftModel struct {
    BaseModel
    Name        string    `json:"name"`
    Type        string    `json:"type"`
    Description string    `json:"description"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

func (AircraftModel) TableName() string {
    return "aircraft_models"
}

type AircraftTransaction struct {
    BaseModel
    AircraftID   uint      `json:"aircraft_id"`
    Amount       float64   `json:"amount"`
    Hours        float64   `json:"hours"`
    InvoiceDate  time.Time `json:"invoice_date"`
    Status       string    `json:"status"`
    Description  string    `json:"description"`
    DeletedAt    gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Aircraft Aircraft `json:"aircraft" gorm:"foreignKey:AircraftID"`
}

func (AircraftTransaction) TableName() string {
    return "aircraft_transactions"
}

type AircraftFee struct {
    BaseModel
    AircraftID   uint    `json:"aircraft_id"`
    HourlyRate   float64 `json:"hourly_rate"`
    ValidFrom    time.Time `json:"valid_from"`
    ValidTo      *time.Time `json:"valid_to"`
    Status       string  `json:"status"`

    // Relationships
    Aircraft Aircraft `json:"aircraft" gorm:"foreignKey:AircraftID"`
}

func (AircraftFee) TableName() string {
    return "aircraft_fees"
}