package models

import (
	"time"

	"gorm.io/gorm"
)

type Training struct {
    BaseModel
    Name            string    `json:"name"`
    Description     string    `json:"description"`
    Title           string    `json:"title"`
    Joy             bool      `json:"joy"`
    FlightDuration  int       `json:"flight_duration"`
    Status          string    `json:"status"`
    DeletedAt       gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Items                  []TrainingItem             `json:"items" gorm:"foreignKey:TrainingID"`
    ReviewItemDefinitions  []ReviewItemDefinition     `json:"review_item_definitions" gorm:"foreignKey:TrainingID"`
    POES                   []TrainingPoes             `json:"poes" gorm:"foreignKey:TrainingID"`
}

func (Training) TableName() string {
    return "trainings"
}

type TrainingItem struct {
    BaseModel
    TrainingID    uint      `json:"training_id"`
    Name          string    `json:"name"`
    TypeID        uint      `json:"type_id"`
    Price         float64   `json:"price"`
    HoursInDay    float64   `json:"hours_in_day"`
    Status        string    `json:"status"`
    DeletedAt     gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Training      Training          `json:"training" gorm:"foreignKey:TrainingID"`
    Type          TrainingItemType  `json:"type" gorm:"foreignKey:TypeID"`
}

func (TrainingItem) TableName() string {
    return "training_items"
}

type TrainingItemType struct {
    BaseModel
    Name        string    `json:"name"`
    UOM         string    `json:"uom"` // unit of measurement: hour, day, part
    Description string    `json:"description"`
}

func (TrainingItemType) TableName() string {
    return "training_item_types"
}

type TrainingPoes struct {
    BaseModel
    TrainingID  uint   `json:"training_id"`
    Group       string `json:"group"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Order       int    `json:"order"`

    // Relationships
    Training Training `json:"training" gorm:"foreignKey:TrainingID"`
}

func (TrainingPoes) TableName() string {
    return "training_poes"
}

type MemberTrainingDocument struct {
    BaseModel
    MemberTrainingID uint       `json:"member_training_id"`
    DocumentID       uint       `json:"document_id"`
    Value            string     `json:"value"`
    Status           string     `json:"status"`
    Note             string     `json:"note"`
    Deadline         *time.Time `json:"deadline"`

    // Relationships
    MemberTraining MemberTraining `json:"member_training" gorm:"foreignKey:MemberTrainingID"`
    Document       CheckDocument  `json:"document" gorm:"foreignKey:DocumentID"`
}

func (MemberTrainingDocument) TableName() string {
    return "member_training_documents"
}

type MemberTrainingStatistic struct {
    BaseModel
    MemberTrainingID uint    `json:"member_training_id"`
    Type             string  `json:"type"`
    Value            float64 `json:"value"`
    Period           string  `json:"period"`

    // Relationships
    MemberTraining MemberTraining `json:"member_training" gorm:"foreignKey:MemberTrainingID"`
}

func (MemberTrainingStatistic) TableName() string {
    return "member_training_statistics"
}

type ReviewItemDefinition struct {
    BaseModel
    TrainingID  uint   `json:"training_id"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Order       int    `json:"order"`
    IsActive    bool   `json:"is_active"`

    // Relationships
    Training Training `json:"training" gorm:"foreignKey:TrainingID"`
}

func (ReviewItemDefinition) TableName() string {
    return "review_item_definitions"
}