package models

import (
	"time"

	"gorm.io/gorm"
)

type MemberSchedule struct {
    BaseModel
    Order                   int       `json:"order"`
    Title                   string    `json:"title"`
    Type                    string    `json:"type"`
    StudentID               uint      `json:"student_id"`
    InstructorID            *uint     `json:"instructor_id"`
    DPEID                   *uint     `json:"dpe_id"`
    TrainingID              uint      `json:"training_id"`
    FlightDate              *int64    `json:"flight_date"` // timestamp in milliseconds
    HobbsIn                 float64   `json:"hobbs_in"`
    HobbsOut                float64   `json:"hobbs_out"`
    GroundHours             float64   `json:"ground_hours"`
    FlightTo                string    `json:"flight_to"`
    FlightFrom              string    `json:"flight_from"`
    Review                  string    `json:"review"`
    Note                    string    `json:"note"`
    Status                  string    `json:"status"` // CREATED, SCHEDULED, VERIFIED BY ADMIN
    AircraftID              *uint     `json:"aircraft_id"`
    InstructorFeeID         *uint     `json:"instructor_fee_id"`
    DPEFeeID                *uint     `json:"dpe_fee_id"`
    AircraftFeeID           *uint     `json:"aircraft_fee_id"`
    EstimatedFlightHours    float64   `json:"estimated_flight_hours"`
    TimezoneID              string    `json:"timezone_id"`
    DeletedAt               gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Student         Member                        `json:"student" gorm:"foreignKey:StudentID"`
    Instructor      *Member                       `json:"instructor" gorm:"foreignKey:InstructorID"`
    DPE             *Member                       `json:"dpe" gorm:"foreignKey:DPEID"`
    Training        Training                      `json:"training" gorm:"foreignKey:TrainingID"`
    Aircraft        *Aircraft                     `json:"aircraft" gorm:"foreignKey:AircraftID"`
    FlightType      *FlightType                   `json:"flight_type" gorm:"foreignKey:Type;references:Type"`
    Attachments     []Attachment                  `json:"attachments" gorm:"foreignKey:DataID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
    Logs            []LogActivity                 `json:"logs" gorm:"foreignKey:DataID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
    LastLog         *LogActivity                  `json:"last_log" gorm:"foreignKey:DataID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
    DPEFee          *MemberInstructorDetail       `json:"dpe_fee" gorm:"foreignKey:DPEFeeID"`
    InstructorFee   *MemberInstructorDetail       `json:"instructor_fee" gorm:"foreignKey:InstructorFeeID"`
    AircraftFee     *AircraftFee                  `json:"aircraft_fee" gorm:"foreignKey:AircraftFeeID"`
    Items           []MemberScheduleItem          `json:"items" gorm:"foreignKey:MemberScheduleID"`
    Confirmation    *MemberScheduleConfirmation   `json:"confirmation" gorm:"foreignKey:MemberScheduleID"`
    Statistic       *MemberScheduleStatistic      `json:"statistic" gorm:"foreignKey:MemberScheduleID"`
    Reviews         []ReviewReview                `json:"reviews" gorm:"foreignKey:MemberScheduleID"`
}

func (MemberSchedule) TableName() string {
    return "member_schedules"
}

type FlightType struct {
    BaseModel
    Type        string `json:"type"`
    Name        string `json:"name"`
    Description string `json:"description"`
}

func (FlightType) TableName() string {
    return "flight_types"
}

type MemberScheduleItem struct {
    BaseModel
    MemberScheduleID uint   `json:"member_schedule_id"`
    ItemType         string `json:"item_type"`
    ItemID           uint   `json:"item_id"`
    Status           string `json:"status"`
    Notes            string `json:"notes"`

    // Relationships
    Schedule MemberSchedule `json:"schedule" gorm:"foreignKey:MemberScheduleID"`
}

func (MemberScheduleItem) TableName() string {
    return "member_schedule_items"
}

type MemberScheduleConfirmation struct {
    BaseModel
    MemberScheduleID uint      `json:"member_schedule_id"`
    ConfirmedBy      uint      `json:"confirmed_by"`
    ConfirmedAt      time.Time `json:"confirmed_at"`
    Status           string    `json:"status"`
    Notes            string    `json:"notes"`

    // Relationships
    Schedule    MemberSchedule `json:"schedule" gorm:"foreignKey:MemberScheduleID"`
    MemberConfirmedBy Member         `json:"confirmed_by_user" gorm:"foreignKey:ConfirmedBy"`
}

func (MemberScheduleConfirmation) TableName() string {
    return "member_schedule_confirmations"
}

type MemberScheduleStatistic struct {
    BaseModel
    MemberScheduleID uint    `json:"member_schedule_id"`
    Type             string  `json:"type"`
    Value            float64 `json:"value"`
    Unit             string  `json:"unit"`

    // Relationships
    Schedule MemberSchedule `json:"schedule" gorm:"foreignKey:MemberScheduleID"`
}

func (MemberScheduleStatistic) TableName() string {
    return "member_schedule_statistics"
}

type ReviewReview struct {
    BaseModel
    MemberScheduleID uint   `json:"member_schedule_id"`
    ReviewerID       uint   `json:"reviewer_id"`
    Rating           int    `json:"rating"`
    Comments         string `json:"comments"`
    Status           string `json:"status"`

    // Relationships
    Schedule MemberSchedule `json:"schedule" gorm:"foreignKey:MemberScheduleID"`
    Reviewer Member         `json:"reviewer" gorm:"foreignKey:ReviewerID"`
}

func (ReviewReview) TableName() string {
    return "review_reviews"
}