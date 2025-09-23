package services

import (
	"fmt"
	"go-admin14dp/config"
	"go-admin14dp/models"
	"go-admin14dp/utils"
	"math"
	"sort"
	"time"
)

type DashboardService struct {
    calculateService *CalculateService
}

func NewDashboardService() *DashboardService {
    return &DashboardService{
        calculateService: NewCalculateService(),
    }
}

// GetTrainings returns today's scheduled trainings
func (s *DashboardService) GetTrainings() []models.MemberSchedule {
    start := time.Now().Truncate(24 * time.Hour).Unix() * 1000
    end := time.Now().AddDate(0, 0, 1).Truncate(24 * time.Hour).Unix() * 1000

    var trainings []models.MemberSchedule
    config.DB.Where("status = ? AND flight_date >= ? AND flight_date <= ?", "SCHEDULED", start, end).
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_schedules.id AND is_deleted.key = 'member_schedule')").
        Order("flight_date ASC").
        Preload("Student").
        Preload("Instructor").
        Preload("Training").
        Preload("Aircraft").
        Find(&trainings)

    return trainings
}

// GetReceivables returns receivable data with pagination and refresh capability
func (s *DashboardService) GetReceivables(offset int, refresh bool) map[string]interface{} {
    if refresh {
        s.LoadProgress()
        s.LoadReceivables()
    }

    var receivables []models.Receivable
    var total int64

    query := config.DB.Model(&models.Receivable{}).Where("balance < ?", 0)
    query.Count(&total)

    query.Order("balance ASC, updated_at DESC").
        Offset((offset - 1) * 5).
        Limit(5).
        Find(&receivables)

    return utils.PaginationResponse(receivables, total, 5, offset)
}

// GetUpcoming returns upcoming data based on type with comprehensive filtering
func (s *DashboardService) GetUpcoming(upcomingType string, offset int) map[string]interface{} {
    switch upcomingType {
    case "Unpaid":
        return s.getUnpaidPayments(offset)
    case "Document":
        return s.getPendingDocuments(offset)
    default:
        return s.getPartialPayments(offset)
    }
}

// getUnpaidPayments returns unpaid payment data
func (s *DashboardService) getUnpaidPayments(offset int) map[string]interface{} {
    var payments []models.MemberTrainingPayment
    var total int64

    query := config.DB.Model(&models.MemberTrainingPayment{}).
        Where("status = ? AND amount > ?", "PENDING", 0).
        Joins("JOIN member_transactions ON member_transactions.id = member_training_payments.member_transaction_id").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_transactions.id AND is_deleted.key = 'member_transaction')")

    query.Count(&total)
    query.Order("updated_at DESC").
        Offset((offset - 1) * 5).
        Limit(5).
        Preload("Transaction").
        Preload("Transaction.Training").
        Preload("Transaction.Training.Member").
        Preload("Transaction.Training.Detail").
        Find(&payments)

    // Enhance data with member and training info
    for i := range payments {
        if payments[i].Transaction.ID != 0 {
            var member models.Member
            config.DB.First(&member, payments[i].Transaction.Training.MemberID)

            var training models.Training
            config.DB.First(&training, payments[i].Transaction.Training.TrainingID)

            // You might want to add these as custom fields to the payment struct
        }
    }

    return utils.PaginationResponse(payments, total, 5, offset)
}

// getPendingDocuments returns pending document data with complex joins
func (s *DashboardService) getPendingDocuments(offset int) map[string]interface{} {
    var documents []models.MemberTrainingDocument
    var total int64

    query := config.DB.Model(&models.MemberTrainingDocument{}).
        Where("member_training_documents.status = ? AND member_training_documents.deadline IS NOT NULL", "PENDING").
        Joins("LEFT JOIN member_trainings ON member_training_documents.member_training_id = member_trainings.id").
        Joins("LEFT JOIN member_transactions ON member_trainings.id = member_transactions.member_training_id").
        Joins("LEFT JOIN members ON members.id = member_trainings.member_id").
        Where("member_transactions.status != ?", "DUE").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_transactions.id AND is_deleted.key = 'member_transaction')").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = members.id AND is_deleted.key = 'member')")

    query.Count(&total)
    query.Order("member_training_documents.deadline ASC").
        Offset((offset - 1) * 5).
        Limit(5).
        Preload("MemberTraining").
        Preload("MemberTraining.Member").
        Preload("MemberTraining.Detail").
        Preload("Document").
        Find(&documents)

    return utils.PaginationResponse(documents, total, 5, offset)
}

// getPartialPayments returns partial payment data with complex aggregation
func (s *DashboardService) getPartialPayments(offset int) map[string]interface{} {
    // This requires a complex query with grouping and having clauses
    type PartialPaymentResult struct {
        models.MemberTrainingPayment
        Total float64 `json:"total"`
    }

    var results []PartialPaymentResult
    var total int64

    // This is a complex SQL query that needs to be adapted to GORM syntax
    query := config.DB.Table("member_training_payments").
        Select("member_training_payments.*, member_transactions.amount - SUM(member_training_payments.amount) as total").
        Joins("LEFT JOIN member_transactions ON member_training_payments.member_transaction_id = member_transactions.id").
        Joins("JOIN member_trainings ON member_transactions.member_training_id = member_trainings.id").
        Joins("JOIN members ON member_trainings.member_id = members.id").
        Where("member_training_payments.status IN ?", []string{"SUCCESS", "PENDING"}).
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_transactions.id AND is_deleted.key = 'member_transaction')").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = members.id AND is_deleted.key = 'member')").
        Group("member_training_payments.member_transaction_id, member_transactions.amount").
        Having("total != ?", 0)

    query.Count(&total)
    query.Order("total DESC").
        Offset((offset - 1) * 5).
        Limit(5).
        Find(&results)

    return utils.PaginationResponse(results, total, 5, offset)
}

// GetCFIPayables returns CFI/CGI payables with refresh capability
func (s *DashboardService) GetCFIPayables(instructorType string, offset int, refresh bool) map[string]interface{} {
    if refresh {
        s.LoadPayable(instructorType)
    }

    var payables []models.Payable
    var total int64

    query := config.DB.Model(&models.Payable{}).Where("type = ? AND balance < ?", instructorType, 0)
    query.Count(&total)
    query.Order("balance ASC").
        Offset((offset - 1) * 5).
        Limit(5).
        Find(&payables)

    return utils.PaginationResponse(payables, total, 5, offset)
}

// GetAircraftPayables returns aircraft payables
func (s *DashboardService) GetAircraftPayables(offset int) map[string]interface{} {
    s.LoadPayable("Aircraft")

    var payables []models.Payable
    var total int64

    query := config.DB.Model(&models.Payable{}).Where("type = ? AND balance < ?", "Aircraft", 0)
    query.Count(&total)
    query.Order("balance ASC").
        Offset((offset - 1) * 5).
        Limit(5).
        Find(&payables)

    return utils.PaginationResponse(payables, total, 5, offset)
}

// GetProgress returns progress data with complex sorting
func (s *DashboardService) GetProgress(offset int, search string, refresh bool) map[string]interface{} {
    if refresh {
        s.LoadProgress()
    }

    var progress []models.MemberProgress
    var total int64

    query := config.DB.Model(&models.MemberProgress{}).
        Where("end != ? AND day_end != ?", 0, 0)

    if search != "" {
        query = query.Where("name LIKE ?", "%"+search+"%")
    }

    query.Count(&total)

    // Complex ordering similar to Laravel's orderByRaw
    query.Order("(end - start) ASC").
        Order("CASE WHEN (end - start) = 0 THEN 0 ELSE 1 END ASC").
        Order("(day_end - day_start) ASC").
        Order("CASE WHEN (day_end - day_start) = 0 THEN 0 ELSE 1 END ASC").
        Offset((offset - 1) * 2).
        Limit(2).
        Find(&progress)

    return utils.PaginationResponse(progress, total, 2, offset)
}

// GetDailyReport generates comprehensive daily report with complex calculations
func (s *DashboardService) GetDailyReport(start, end string) map[string]interface{} {
    startTime := s.parseDate(start).Unix() * 1000
    endTime := s.parseDate(end+" 23:59:59").Unix() * 1000
    var dateFilter *string
    if start != end {
        dateFilter = &end
    }

    // Calculate receipt from successful payments
    var totalReceipt float64
    config.DB.Model(&models.MemberTrainingPayment{}).
        Where("DATE(payment_date) >= ? AND DATE(payment_date) <= ? AND status = ?", start, end, "SUCCESS").
        Select("COALESCE(SUM(amount), 0)").Scan(&totalReceipt)

    // Get new students registered in date range
    var students []models.Member
    config.DB.Raw(`
        SELECT members.* FROM members
        JOIN model_has_roles ON model_has_roles.model_id = members.id
        JOIN roles ON roles.id = model_has_roles.role_id AND roles.name = 'STUDENT'
        WHERE DATE(members.created_at) >= ? AND DATE(members.created_at) <= ?
        AND NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = members.id AND is_deleted.key = 'member')
    `, start, end).Scan(&students)

    // Get flight schedules
    var flightSchedules []models.MemberSchedule
    config.DB.Joins("JOIN flight_types ON flight_types.type = member_schedules.type").
        Where("flight_types.type = ? AND member_schedules.status != ? AND member_schedules.flight_date BETWEEN ? AND ?",
            "flight", "CREATED", startTime, endTime).
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_schedules.id AND is_deleted.key = 'member_schedule')").
        Find(&flightSchedules)

    // Get ground schedules
    var groundSchedules []models.MemberSchedule
    config.DB.Joins("JOIN flight_types ON flight_types.type = member_schedules.type").
        Where("flight_types.type != ? AND member_schedules.status != ? AND member_schedules.flight_date BETWEEN ? AND ?",
            "flight", "CREATED", startTime, endTime).
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_schedules.id AND is_deleted.key = 'member_schedule')").
        Find(&groundSchedules)

    // Get instructor data with complex calculations
    instructors := s.getInstructorData(dateFilter)
    studentsData := s.getStudentData(dateFilter)
    ownerships := s.getOwnershipData(dateFilter)

    return map[string]interface{}{
        "status":       true,
        "message":      "Get data report success",
        "receipt":      math.Round(totalReceipt*100) / 100,
        "students":     len(students),
        "dataStudents": students,
        "flight":       len(flightSchedules),
        "ground":       len(groundSchedules),
        "instructor":   instructors,
        "student":      studentsData,
        "ownership":    ownerships,
    }
}

// getInstructorData calculates instructor data with financial information
func (s *DashboardService) getInstructorData(dateFilter *string) []map[string]interface{} {
    var instructors []models.Member
    config.DB.Raw(`
        SELECT members.* FROM members
        JOIN model_has_roles ON model_has_roles.model_id = members.id
        JOIN roles ON roles.id = model_has_roles.role_id AND roles.name = 'INSTRUCTOR'
        WHERE NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = members.id AND is_deleted.key = 'member')
        ORDER BY members.id DESC
    `).Scan(&instructors)

    result := []map[string]interface{}{}

    for _, instructor := range instructors {
        // Check if instructor has CFI role
        var cfiCount int64
        config.DB.Raw(`
            SELECT COUNT(*) FROM model_has_roles
            JOIN roles ON roles.id = model_has_roles.role_id
            WHERE model_has_roles.model_id = ? AND roles.name = 'CFI'
        `, instructor.ID).Scan(&cfiCount)

        var recap map[string]interface{}
        if cfiCount > 0 {
            recap = s.calculateService.InstructorRecap(instructor.ID, "CFI", dateFilter)
        } else {
            recap = s.calculateService.InstructorRecap(instructor.ID, "CGI", dateFilter)
        }

        instructorData := map[string]interface{}{
            "id":       instructor.ID,
            "nickname": instructor.Nickname,
            "email":    instructor.Email,
            "recap":    recap,
        }

        result = append(result, instructorData)
    }

    // Sort by available - total amount (ascending)
    sort.Slice(result, func(i, j int) bool {
        iRecap := result[i]["recap"].(map[string]interface{})
        jRecap := result[j]["recap"].(map[string]interface{})

        iBalance := iRecap["available_amount"].(float64) - iRecap["total_amount"].(float64)
        jBalance := jRecap["available_amount"].(float64) - jRecap["total_amount"].(float64)

        return iBalance < jBalance
    })

    return result
}

// getStudentData calculates student data with receivables
func (s *DashboardService) getStudentData(dateFilter *string) []map[string]interface{} {
    var students []models.Member
    config.DB.Raw(`
        SELECT members.* FROM members
        JOIN model_has_roles ON model_has_roles.model_id = members.id
        JOIN roles ON roles.id = model_has_roles.role_id AND roles.name = 'STUDENT'
        WHERE NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = members.id AND is_deleted.key = 'member')
        ORDER BY members.id DESC
    `).Preload("Trainings").Scan(&students)

    result := []map[string]interface{}{}

    for _, student := range students {
        balance := 0.0
        available := []map[string]interface{}{}

        for _, training := range student.Trainings {
            data := s.calculateService.ExceededTraining(training.TrainingID, student.ID, false, dateFilter)
            total := data["payment"].(float64) - data["amount"].(float64)
            balance += total
            available = append(available, data)
        }

        studentData := map[string]interface{}{
            "id":         student.ID,
            "nickname":   student.Nickname,
            "email":      student.Email,
            "available":  available,
            "receivable": map[string]interface{}{
                "balance": balance,
            },
        }

        result = append(result, studentData)
    }

    // Sort by balance (ascending)
    sort.Slice(result, func(i, j int) bool {
        iBalance := result[i]["receivable"].(map[string]interface{})["balance"].(float64)
        jBalance := result[j]["receivable"].(map[string]interface{})["balance"].(float64)
        return iBalance < jBalance
    })

    return result
}

// getOwnershipData calculates ownership data with aircraft balances
func (s *DashboardService) getOwnershipData(dateFilter *string) []map[string]interface{} {
    var ownerships []models.Ownership
    config.DB.Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = ownerships.id AND is_deleted.key = 'ownership')").
        Preload("Aircraft").
        Find(&ownerships)

    result := []map[string]interface{}{}

    for _, ownership := range ownerships {
        total := 0.0

        for _, aircraft := range ownership.Aircraft {
            recap := s.calculateService.AircraftRecap(aircraft, dateFilter)
            total += recap["available_amount"].(float64) - recap["total_amount"].(float64)
        }

        ownershipData := map[string]interface{}{
            "id":      ownership.ID,
            "name":    ownership.Name,
            "balance": total,
        }

        result = append(result, ownershipData)
    }

    // Sort by balance (ascending)
    sort.Slice(result, func(i, j int) bool {
        return result[i]["balance"].(float64) < result[j]["balance"].(float64)
    })

    return result
}

// GetCounter returns counter data
func (s *DashboardService) GetCounter() map[string]interface{} {
    var count int64
    config.DB.Model(&models.MemberSchedule{}).
        Where("status = ? AND flight_date IS NULL", "SCHEDULED").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_schedules.id AND is_deleted.key = 'member_schedule')").
        Count(&count)

    return map[string]interface{}{
        "status":   true,
        "message":  "Get counter success",
        "schedule": count,
    }
}

// LoadProgress loads and calculates all progress data
func (s *DashboardService) LoadProgress() {
    // Clear existing progress
    config.DB.Exec("TRUNCATE TABLE member_progress")

    var members []models.Member
    config.DB.Raw(`
        SELECT members.* FROM members
        JOIN model_has_roles ON model_has_roles.model_id = members.id
        JOIN roles ON roles.id = model_has_roles.role_id AND roles.name = 'STUDENT'
        ORDER BY members.id DESC
    `).Preload("Trainings").
        Preload("Trainings.Detail").
        Find(&members)

    for _, member := range members {
        for _, training := range member.Trainings {
            // Calculate complex progress data
            dayInHour := 0.0

            var transactions []models.MemberTransaction
            config.DB.Where("member_training_id = ?", training.ID).
                Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_transactions.id AND is_deleted.key = 'member_transaction')").
                Preload("Details").
                Preload("Details.TrainingItem").
                Preload("Details.TrainingItem.Type").
                Find(&transactions)

            for _, transaction := range transactions {
                for _, detail := range transaction.Details {
                    if detail.TrainingItem.Type.UOM == "day" && detail.TrainingItem.HoursInDay > 0 {
                        if detail.TrainingItem.TrainingID == training.TrainingID {
                            dayInHour = detail.TrainingItem.HoursInDay
                        }
                    }
                }
            }

            progress := s.calculateService.Progress(training, member)
            start := s.calculateService.UsedHours(training.TrainingID, member.ID, nil)
            end := progress["end"].(float64)

            var dayStart float64
            if dayInHour > 0 {
                dayStart = math.Round((s.calculateService.UsedDays(training.TrainingID, member.ID, nil)/dayInHour)*100) / 100
            } else {
                exceededData := s.calculateService.ExceededTraining(training.TrainingID, member.ID, false, nil)
                dayStart = exceededData["daysUsedProgress"].(float64)
            }

            dayEnd := progress["dayEnd"].(float64)
            groundStart := s.calculateService.UsedPart(training.TrainingID, member.ID, nil)
            groundStartEnd := progress["groundStartEnd"].(float64)

            models.CreateProgress(
                member.Nickname,
                fmt.Sprintf("/transaction?id=%d", member.ID),
                training.Detail.Name,
                start,
                end,
                member.ID,
                dayStart,
                dayEnd,
                groundStart,
                groundStartEnd,
            )
        }
    }
}

// LoadReceivables loads and calculates all receivable data
func (s *DashboardService) LoadReceivables() {
    // Clear existing receivables
    config.DB.Exec("TRUNCATE TABLE receivables")
    s.LoadProgress()

    var members []models.Member
    config.DB.Raw(`
        SELECT members.* FROM members
        JOIN model_has_roles ON model_has_roles.model_id = members.id
        JOIN roles ON roles.id = model_has_roles.role_id AND roles.name = 'STUDENT'
        ORDER BY members.id DESC
    `).Preload("Trainings").
        Preload("Trainings.Detail").
        Preload("Progress").
        Find(&members)

    for _, member := range members {
        for _, training := range member.Trainings {
            data := s.calculateService.ExceededTraining(training.TrainingID, member.ID, false, nil)
            total := data["payment"].(float64) - data["amount"].(float64)
            models.CreateReceivable(
                member.Nickname,
                training.Detail.Name,
                fmt.Sprintf("/transaction?id=%d", member.ID),
                total,
                member.ID,
            )
        }
    }
}

// LoadPayable loads and calculates payable data for specific type
func (s *DashboardService) LoadPayable(memberType string) {
    // Clear existing payables for this type
    config.DB.Where("type = ?", memberType).Delete(&models.Payable{})

    if memberType == "Aircraft" {
        s.loadAircraftPayables()
    } else {
        s.loadInstructorPayables(memberType)
    }
}

// loadAircraftPayables loads payables for aircraft owners
func (s *DashboardService) loadAircraftPayables() {
    var owners []models.Ownership
    config.DB.Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = ownerships.id AND is_deleted.key = 'ownership')").
        Preload("Aircraft").
        Find(&owners)

    for _, owner := range owners {
        total := 0.0

        for _, aircraft := range owner.Aircraft {
            recap := s.calculateService.AircraftRecap(aircraft, nil)
            total += recap["available_amount"].(float64) - recap["total_amount"].(float64)
        }

        models.CreatePayable(map[string]interface{}{
            "name":     owner.Name,
            "type":     "Aircraft",
            "balance":  total,
            "data_id":  owner.ID,
        })
    }
}

// loadInstructorPayables loads payables for instructors
func (s *DashboardService) loadInstructorPayables(memberType string) {
    var instructors []models.Member
    config.DB.Raw(`
        SELECT members.* FROM members
        JOIN model_has_roles ON model_has_roles.model_id = members.id
        JOIN roles ON roles.id = model_has_roles.role_id AND roles.name = ?
        WHERE NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = members.id AND is_deleted.key = 'member')
    `, memberType).Find(&instructors)

    for _, instructor := range instructors {
        recap := s.calculateService.InstructorRecap(instructor.ID, memberType, nil)
        total := recap["available_amount"].(float64) - recap["total_amount"].(float64)

        models.CreatePayable(map[string]interface{}{
            "name":     instructor.Nickname,
            "type":     memberType,
            "balance":  total,
            "data_id":  instructor.ID,
        })
    }
}

// GetStudentBalance returns comprehensive student balance calculation
func (s *DashboardService) GetStudentBalance(memberID uint) []map[string]interface{} {
    return s.calculateService.StudentBalance(memberID)
}

// Helper function to parse date
func (s *DashboardService) parseDate(dateStr string) time.Time {
    layouts := []string{
        "2006-01-02 15:04:05",
        "2006-01-02",
        "02/01/2006",
        "02-01-2006",
    }

    for _, layout := range layouts {
        if t, err := time.Parse(layout, dateStr); err == nil {
            return t
        }
    }

    return time.Now()
}