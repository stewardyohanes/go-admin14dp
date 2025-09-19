package dto

type DashboardResponse struct {
	Trainings []TrainingDTO `json:"trainings"`
}

type TrainingDTO struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

type GetTodaysTrainingsRequest struct {
	Filter string `query:"filter"`
	Limit  int    `query:"limit"`
	Offset int    `query:"offset"`
}

type ScheduleDTO struct {
	ID             uint   `json:"id"`
	Title          string `json:"title"`
	FlightDate     *int64 `json:"flight_date"`
	Status         string `json:"status"`
	MemberName     string `json:"member_name"`
	InstructorName string `json:"instructor_name"`
}

type GetDailyReportRequest struct {
	StartDate string `query:"start" validate:"required,datetime=2006-01-02"`
	EndDate   string `query:"end" validate:"required,datetime=2006-01-02"`
}

type DailyReportResponse struct {
	Receipt    float64            `json:"receipt"`
	Students   int                `json:"students"`
	Flight     int                `json:"flight"`
	Ground     int                `json:"ground"`
	Instructor []MemberBalanceDTO `json:"instructor"`
	Student    []MemberBalanceDTO `json:"student"`
	Ownership  []OwnershipDTO     `json:"ownership"`
}

type MemberBalanceDTO struct {
	ID      uint     `json:"id"`
	Name    string   `json:"name"`
	Balance float64  `json:"balance"`
	Avatar  *string  `json:"avatar"`
	Roles   []string `json:"roles,omitempty"`
}

type OwnershipDTO struct {
	ID       uint    `json:"id"`
	Name     string  `json:"name"`
	Location *string `json:"location"`
	Balance  float64 `json:"balance"`
}

type PaginatedResponse[T any] struct {
	Data        []T   `json:"data"`
	Total       int64 `json:"total"`
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	PerPage     int   `json:"per_page"`
}

// Additional DTOs for missing endpoints
type GetReceivablesRequest struct {
	Refresh bool `query:"refresh"`
	Limit   int  `query:"limit"`
	Offset  int  `query:"offset"`
}

type ReceivableDTO struct {
	ID         uint    `json:"id"`
	MemberName string  `json:"member_name"`
	Balance    float64 `json:"balance"`
	Type       string  `json:"type"`
	Link       string  `json:"link"`
}

type GetUpcomingRequest struct {
	Type   string `query:"type"`
	Limit  int    `query:"limit"`
	Offset int    `query:"offset"`
}

type UpcomingDTO struct {
	ID         uint    `json:"id"`
	Type       string  `json:"type"`
	Title      string  `json:"title"`
	MemberName string  `json:"member_name"`
	Amount     float64 `json:"amount"`
	DueDate    string  `json:"due_date"`
}

type GetCFIPayablesRequest struct {
	Type    string `query:"type"`
	Refresh bool   `query:"refresh"`
	Limit   int    `query:"limit"`
	Offset  int    `query:"offset"`
}

type PayableDTO struct {
	ID      uint    `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Balance float64 `json:"balance"`
}

type GetAircraftPayablesRequest struct {
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

type GetProgressRequest struct {
	Refresh bool   `query:"refresh"`
	Search  string `query:"search"`
	Limit   int    `query:"limit"`
	Offset  int    `query:"offset"`
}

type ProgressDTO struct {
	ID           uint    `json:"id"`
	MemberName   string  `json:"member_name"`
	TrainingName string  `json:"training_name"`
	Start        float64 `json:"start"`
	End          float64 `json:"end"`
	DayStart     float64 `json:"day_start"`
	DayEnd       float64 `json:"day_end"`
	Link         string  `json:"link"`
}

type GetStudentBalanceRequest struct {
	MemberID uint `param:"id"`
}