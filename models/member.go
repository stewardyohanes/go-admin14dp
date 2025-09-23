package models

import (
	"time"

	"gorm.io/gorm"
)

type Member struct {
    BaseModel
    Greeting                 string     `json:"greeting"`
    NumberID                 string     `json:"number_id"`
    FirstName                string     `json:"first_name"`
    MiddleName               string     `json:"middle_name"`
    LastName                 string     `json:"last_name"`
    Nickname                 string     `json:"nickname"`
    Email                    string     `json:"email"`
    EmailVerifiedAt          *time.Time `json:"email_verified_at"`
    Password                 string     `json:"-"`
    Suffix                   string     `json:"suffix"`
    Address                  string     `json:"address"`
    City                     string     `json:"city"`
    State                    string     `json:"state"`
    Postal                   string     `json:"postal"`
    Country                  string     `json:"country"`
    HomePhone                string     `json:"home_phone"`
    CellPhone                string     `json:"cell_phone"`
    WorkPhone                string     `json:"work_phone"`
    Fax                      string     `json:"fax"`
    DriverLicenseNumber      string     `json:"driver_license_number"`
    DriverLicenseState       string     `json:"driver_license_state"`
    PreviousAddress          string     `json:"previous_address"`
    EmergencyContactName     string     `json:"emergency_contact_name"`
    EmergencyContactPhone    string     `json:"emergency_contact_phone"`
    EmergencyContactRelation string     `json:"emergency_contact_relation"`
    Height                   string     `json:"height"`
    Weight                   string     `json:"weight"`
    HairColor                string     `json:"hair_color"`
    EyeColor                 string     `json:"eye_color"`
    Gender                   string     `json:"gender"`
    DeletedAt                gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Trainings               []MemberTraining               `json:"trainings" gorm:"foreignKey:MemberID"`
    Progress                []MemberProgress               `json:"progress" gorm:"foreignKey:DataID"`
    InstructorTransactions  []MemberInstructorTransaction  `json:"instructor_transactions" gorm:"foreignKey:InstructorID"`
    StudentTransactions     []MemberInstructorTransaction  `json:"student_transactions" gorm:"foreignKey:StudentID"`
    SchedulesAsStudent      []MemberSchedule               `json:"schedules_as_student" gorm:"foreignKey:StudentID"`
    SchedulesAsInstructor   []MemberSchedule               `json:"schedules_as_instructor" gorm:"foreignKey:InstructorID"`
    SchedulesAsDPE          []MemberSchedule               `json:"schedules_as_dpe" gorm:"foreignKey:DPEID"`
    InstructorDetails       []MemberInstructorDetail       `json:"instructor_details" gorm:"foreignKey:InstructorID"`
    Documents               []MemberDocument               `json:"documents" gorm:"foreignKey:MemberID"`

    // Custom fields for balance calculations
    Receivable              map[string]interface{}         `json:"receivable" gorm:"-"`
    Available               []map[string]interface{}       `json:"available" gorm:"-"`
    Recap                   map[string]interface{}         `json:"recap" gorm:"-"`
}

func (Member) TableName() string {
    return "members"
}

// HasRole checks if member has specific role
func (m *Member) HasRole(roleName string) bool {
    // Implementation would check model_has_roles table
    return false
}

type MemberTraining struct {
    BaseModel
    MemberID   uint `json:"member_id"`
    TrainingID uint `json:"training_id"`
    POES       bool `json:"poes"`
    Flight     bool `json:"flight"`

    // Relationships
    Member       Member                   `json:"member" gorm:"foreignKey:MemberID"`
    Detail       Training                 `json:"detail" gorm:"foreignKey:TrainingID"`
    Transactions []MemberTransaction      `json:"transactions" gorm:"foreignKey:MemberTrainingID"`
    Documents    []MemberTrainingDocument `json:"documents" gorm:"foreignKey:MemberTrainingID"`
    Statistics   []MemberTrainingStatistic `json:"statistics" gorm:"foreignKey:MemberTrainingID"`
}

func (MemberTraining) TableName() string {
    return "member_trainings"
}

type MemberInstructorDetail struct {
    BaseModel
    InstructorID       uint      `json:"instructor_id"`
    FlightHourlyRate   float64   `json:"flight_hourly_rate"`
    GroundHourlyRate   float64   `json:"ground_hourly_rate"`
    Status             string    `json:"status"`
    ValidFrom          time.Time `json:"valid_from"`
    ValidTo            time.Time `json:"valid_to"`

    // Relationships
    Instructor Member `json:"instructor" gorm:"foreignKey:InstructorID"`
}

func (MemberInstructorDetail) TableName() string {
    return "member_instructor_details"
}

type MemberDocument struct {
    BaseModel
    MemberID   uint   `json:"member_id"`
    DocumentID uint   `json:"document_id"`
    Status     string `json:"status"`

    // Relationships
    Member   Member        `json:"member" gorm:"foreignKey:MemberID"`
    Document CheckDocument `json:"document" gorm:"foreignKey:DocumentID"`
}

func (MemberDocument) TableName() string {
    return "member_documents"
}