package models

import (
	"time"

	"gorm.io/gorm"
)

type MemberTransaction struct {
    BaseModel
    OrderID           string    `json:"order_id"`
    Amount            float64   `json:"amount"`
    Description       string    `json:"description"`
    MemberTrainingID  uint      `json:"member_training_id"`
    Status            string    `json:"status"`
    DeletedAt         gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Training    MemberTraining              `json:"training" gorm:"foreignKey:MemberTrainingID"`
    Details     []MemberTrainingDetail      `json:"details" gorm:"foreignKey:MemberTransactionID"`
    Payments    []MemberTrainingPayment     `json:"payments" gorm:"foreignKey:MemberTransactionID"`
    Attachments []MemberTransactionApproval `json:"attachments" gorm:"foreignKey:MemberTransactionID"`
}

func (MemberTransaction) TableName() string {
    return "member_transactions"
}

type MemberTrainingDetail struct {
    BaseModel
    MemberTransactionID uint    `json:"member_transaction_id"`
    TrainingItemID      uint    `json:"training_item_id"`
    Remarks             string  `json:"remarks"`
    Amount              float64 `json:"amount"`
    Quantity            float64 `json:"quantity"`

    // Relationships
    Transaction  MemberTransaction `json:"transaction" gorm:"foreignKey:MemberTransactionID"`
    TrainingItem TrainingItem      `json:"training_item" gorm:"foreignKey:TrainingItemID"`
}

func (MemberTrainingDetail) TableName() string {
    return "member_training_details"
}

type MemberTransactionApproval struct {
    BaseModel
    MemberTransactionID uint   `json:"member_transaction_id"`
    AttachmentPath      string `json:"attachment_path"`
    Status              string `json:"status"`
    ApprovedBy          *uint  `json:"approved_by"`
    ApprovedAt          *time.Time `json:"approved_at"`
    Notes               string `json:"notes"`

    // Relationships
    Transaction MemberTransaction `json:"transaction" gorm:"foreignKey:MemberTransactionID"`
    Approver    *Member          `json:"approver" gorm:"foreignKey:ApprovedBy"`
}

func (MemberTransactionApproval) TableName() string {
    return "member_transaction_approvals"
}

type MemberInstructorTransaction struct {
    BaseModel
    InstructorID     uint      `json:"instructor_id"`
    InvoiceNumber    string    `json:"invoice_number"`
    PaymentDate      time.Time `json:"payment_date"`
    DueDate          time.Time `json:"due_date"`
    Amount           float64   `json:"amount"`
    GroundAmount     float64   `json:"ground_amount"`
    FlightAmount     float64   `json:"flight_amount"`
    FlightHours      float64   `json:"flight_hours"`
    GroundHours      float64   `json:"ground_hours"`
    Remarks          string    `json:"remarks"`
    InstructorFeeID  *uint     `json:"instructor_fee_id"`
    BankID           *uint     `json:"bank_id"`
    Status           string    `json:"status"`
    StudentID        *uint     `json:"student_id"`
    DeletedAt        gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Relationships
    Instructor   Member                    `json:"instructor" gorm:"foreignKey:InstructorID"`
    Student      *Member                   `json:"student" gorm:"foreignKey:StudentID"`
    Bank         *Bank                     `json:"bank" gorm:"foreignKey:BankID"`
    Attachments  []Attachment              `json:"attachments" gorm:"foreignKey:DataID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
    Fee          *MemberInstructorDetail   `json:"fee" gorm:"foreignKey:InstructorFeeID"`
}

func (MemberInstructorTransaction) TableName() string {
    return "member_instructor_transactions"
}