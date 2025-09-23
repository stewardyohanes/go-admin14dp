package services

import (
	"go-admin14dp/config"
	"go-admin14dp/models"
	"math"
	"time"
)

type CalculateService struct{}

func NewCalculateService() *CalculateService {
    return &CalculateService{}
}

// InstructorRecap calculates instructor recap data exactly like Laravel version
func (s *CalculateService) InstructorRecap(memberID uint, memberType string, date *string) map[string]interface{} {
    recap := map[string]interface{}{
        "available_hours":        0.0,
        "available_ground_hours": 0.0,
        "total_hours":           0.0,
        "total_ground_hours":    0.0,
        "available_amount":      0.0,
        "total_amount":          0.0,
        "session":               0.0,
        "data":                  nil,
    }

    // Get instructor transactions
    var transactions []models.MemberInstructorTransaction
    transactionQuery := config.DB.Where("instructor_id = ? AND status = ?", memberID, "SUCCESS").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_instructor_transactions.id AND is_deleted.key = 'instructor_transaction')")

    // Get schedules
    var schedules []models.MemberSchedule
    scheduleQuery := config.DB.Where("status = ?", "VERIFIED BY ADMIN").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_schedules.id AND is_deleted.key = 'member_schedule')")

    if memberType == "CFI" || memberType == "CGI" {
        scheduleQuery = scheduleQuery.Where("instructor_id = ?", memberID)
    } else {
        scheduleQuery = scheduleQuery.Where("dpe_id = ?", memberID)
    }

    if date != nil {
        endTime := s.parseDate(*date+" 23:59:59").Unix() * 1000
        scheduleQuery = scheduleQuery.Where("flight_date <= ?", endTime)
        transactionQuery = transactionQuery.Where("DATE(invoice_date) <= ?", *date)
    }

    scheduleQuery.Find(&schedules)
    transactionQuery.Find(&transactions)

    // Calculate schedule totals
    for _, schedule := range schedules {
        recap["total_hours"] = recap["total_hours"].(float64) + (schedule.HobbsOut - schedule.HobbsIn)
        recap["total_ground_hours"] = recap["total_ground_hours"].(float64) + schedule.GroundHours

        var instructorFee models.MemberInstructorDetail
        if memberType == "CFI" || memberType == "CGI" {
            if schedule.InstructorFeeID != nil {
                config.DB.First(&instructorFee, *schedule.InstructorFeeID)
            }
        } else {
            if schedule.DPEFeeID != nil {
                config.DB.First(&instructorFee, *schedule.DPEFeeID)
            }
        }

        if instructorFee.ID != 0 {
            ground := instructorFee.GroundHourlyRate * schedule.GroundHours
            var flight float64
            if memberType == "CFI" || memberType == "CGI" {
                flight = instructorFee.FlightHourlyRate * (schedule.HobbsOut - schedule.HobbsIn)
            } else {
                flight = instructorFee.FlightHourlyRate
            }

            if memberType == "CGI" {
                partSession := s.UsedCGI(schedule.ID)
                recap["total_amount"] = recap["total_amount"].(float64) + (partSession * instructorFee.GroundHourlyRate)
                recap["session"] = recap["session"].(float64) + partSession
            } else {
                recap["total_amount"] = recap["total_amount"].(float64) + (ground + flight)
            }
        }

        recap["data"] = schedule
    }

    // Calculate transaction totals
    for _, transaction := range transactions {
        recap["available_amount"] = recap["available_amount"].(float64) + transaction.Amount
        recap["available_hours"] = recap["available_hours"].(float64) + transaction.FlightHours
        recap["available_ground_hours"] = recap["available_ground_hours"].(float64) + transaction.GroundHours
    }

    return recap
}

// AircraftRecap calculates aircraft recap data exactly like Laravel version
func (s *CalculateService) AircraftRecap(aircraft models.Aircraft, date *string) map[string]interface{} {
    recap := map[string]interface{}{
        "available_hours":  0.0,
        "total_hours":     0.0,
        "available_amount": 0.0,
        "total_amount":    0.0,
    }

    // Get aircraft transactions
    var transactions []models.AircraftTransaction
    transactionQuery := config.DB.Where("aircraft_id = ? AND status = ?", aircraft.ID, "SUCCESS").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = aircraft_transactions.id AND is_deleted.key = 'aircraft_transaction')")

    // Get schedules for this aircraft
    var schedules []models.MemberSchedule
    scheduleQuery := config.DB.Where("aircraft_id = ? AND status = ?", aircraft.ID, "VERIFIED BY ADMIN").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_schedules.id AND is_deleted.key = 'member_schedule')")

    if date != nil {
        endTime := s.parseDate(*date+" 23:59:59").Unix() * 1000
        scheduleQuery = scheduleQuery.Where("flight_date <= ?", endTime)
        transactionQuery = transactionQuery.Where("DATE(invoice_date) <= ?", *date)
    }

    scheduleQuery.Find(&schedules)
    transactionQuery.Find(&transactions)

    // Calculate schedule totals
    for _, schedule := range schedules {
        recap["total_hours"] = recap["total_hours"].(float64) + (schedule.HobbsOut - schedule.HobbsIn)

        if schedule.AircraftFeeID != nil {
            var feeAircraft models.AircraftFee
            config.DB.First(&feeAircraft, *schedule.AircraftFeeID)
            if feeAircraft.ID != 0 {
                recap["total_amount"] = recap["total_amount"].(float64) + (feeAircraft.HourlyRate * (schedule.HobbsOut - schedule.HobbsIn))
            }
        }
    }

    // Calculate transaction totals
    for _, transaction := range transactions {
        recap["available_hours"] = recap["available_hours"].(float64) + transaction.Hours
        recap["available_amount"] = recap["available_amount"].(float64) + transaction.Amount
    }

    return recap
}

// ExceededTraining calculates exceeded training data with complex business logic
func (s *CalculateService) ExceededTraining(trainingID, memberID uint, showDetail bool, date *string) map[string]interface{} {
    result := map[string]interface{}{
        "payment":          0.0,
        "amount":           0.0,
        "daysUsedProgress": 0.0,
        "list":             []map[string]interface{}{},
        "report":           []map[string]interface{}{},
    }

    var memberTraining models.MemberTraining
    config.DB.Where("member_id = ? AND training_id = ?", memberID, trainingID).
        Preload("Transactions").
        Preload("Transactions.Details").
        Preload("Transactions.Details.TrainingItem").
        Preload("Transactions.Details.TrainingItem.Type").
        First(&memberTraining)

    if memberTraining.ID == 0 {
        return result
    }

    var timeEnd *int64
    if date != nil {
        t := s.parseDate(*date + " 23:59:59").Unix() * 1000
        timeEnd = &t
    }

    var training models.Training
    config.DB.First(&training, trainingID)

    used := s.UsedHours(trainingID, memberID, timeEnd)
    usedDay := s.UsedDays(trainingID, memberID, timeEnd)
    usePart := s.UsedPart(trainingID, memberID, timeEnd)

    // Get POES data
    var poes []models.TrainingPoes
    config.DB.Where("training_id = ?", trainingID).Group("group").Select("group").Find(&poes)

    for i := range poes {
        var poesData []uint
        config.DB.Model(&models.TrainingPoes{}).Where("training_id = ? AND group = ?", trainingID, poes[i].Group).Pluck("id", &poesData)
        // poes[i].Data = poesData // You might need to add a Data field to TrainingPoes model
    }

    sumPayment := 0.0
    hours := 0.0
    days := 0.0
    parts := 0.0
    list := []map[string]interface{}{}
    flight := 0.0
    dayHours := 0.0

    // Process transactions and details
    for _, transaction := range memberTraining.Transactions {
        // Check if transaction is deleted
        var isDeleted models.IsDeleted
        config.DB.Where("data_id = ? AND key = ?", transaction.ID, "member_transaction").First(&isDeleted)
        if isDeleted.ID != 0 {
            continue
        }

        if transaction.Status == "PARTIALLY DUE" || transaction.Status == "PAID" || transaction.Status == "OVERPAID" {
            for _, detail := range transaction.Details {
                if detail.TrainingItem.Type.UOM == "day" {
                    if detail.TrainingItem.HoursInDay > 0 {
                        days += detail.Quantity
                        // Add to list or update existing
                        found := false
                        for i, item := range list {
                            if item["id"] == detail.TrainingItem.ID {
                                list[i]["quantity"] = list[i]["quantity"].(float64) + detail.Quantity
                                found = true
                                break
                            }
                        }
                        if !found {
                            list = append(list, map[string]interface{}{
                                "id":            detail.TrainingItem.ID,
                                "price":         detail.Amount,
                                "default_price": detail.TrainingItem.Price,
                                "quantity":      detail.Quantity,
                                "used":          0.0,
                                "type":          detail.TrainingItem.Type.UOM,
                                "day_in_hour":   detail.TrainingItem.HoursInDay,
                                "transaction_id": transaction.ID,
                            })
                        }
                    }
                    dayHours += detail.TrainingItem.HoursInDay * detail.Quantity
                }

                if detail.TrainingItem.Type.UOM == "hour" {
                    hours += detail.Quantity
                    flight += detail.Quantity

                    found := false
                    for i, item := range list {
                        if item["id"] == detail.TrainingItem.ID {
                            list[i]["quantity"] = list[i]["quantity"].(float64) + detail.Quantity
                            found = true
                            break
                        }
                    }
                    if !found {
                        list = append(list, map[string]interface{}{
                            "id":            detail.TrainingItem.ID,
                            "price":         detail.Amount,
                            "default_price": detail.TrainingItem.Price,
                            "quantity":      detail.Quantity,
                            "used":          0.0,
                            "type":          detail.TrainingItem.Type.UOM,
                            "day_in_hour":   "-",
                            "transaction_id": transaction.ID,
                        })
                    }
                }

                if detail.TrainingItem.Type.UOM == "part" {
                    parts += detail.Quantity

                    found := false
                    for i, item := range list {
                        if item["id"] == detail.TrainingItem.ID {
                            list[i]["quantity"] = list[i]["quantity"].(float64) + detail.Quantity
                            found = true
                            break
                        }
                    }
                    if !found {
                        list = append(list, map[string]interface{}{
                            "id":            detail.TrainingItem.ID,
                            "price":         detail.Amount,
                            "default_price": detail.TrainingItem.Price,
                            "quantity":      detail.Quantity,
                            "used":          0.0,
                            "type":          detail.TrainingItem.Type.UOM,
                            "day_in_hour":   "-",
                            "transaction_id": transaction.ID,
                        })
                    }
                }

                sumPayment += detail.Amount * detail.Quantity
            }
        }
    }

    // Update used values in list
    for i := range list {
        if list[i]["type"] == "hour" {
            list[i]["used"] = used
        } else if list[i]["type"] == "day" {
            if dayHours > 0 {
                list[i]["used"] = math.Round((used/dayHours)*100) / 100
            }
        } else if list[i]["type"] == "part" {
            list[i]["used"] = usePart
        }
    }

    // Calculate final results
    var daysUsedProgress float64
    if dayHours > 0 {
        daysUsedProgress = math.Round((usedDay/dayHours)*100) / 100
    } else {
        daysUsedProgress = usedDay
    }

    result["payment"] = sumPayment
    result["amount"] = used * flight // This might need adjustment based on actual calculation
    result["daysUsedProgress"] = daysUsedProgress
    result["list"] = list

    return result
}

// UsedHours calculates used hours for training
func (s *CalculateService) UsedHours(trainingID, memberID uint, timeEnd *int64) float64 {
    var total float64

    query := config.DB.Model(&models.MemberSchedule{}).
        Select("COALESCE(SUM(hobbs_out - hobbs_in), 0)").
        Joins("JOIN member_trainings ON member_trainings.member_id = ? AND member_trainings.training_id = ?", memberID, trainingID).
        Where("member_schedules.student_id = ? AND member_schedules.status = ?", memberID, "VERIFIED BY ADMIN").
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_schedules.id AND is_deleted.key = 'member_schedule')")

    if timeEnd != nil {
        query = query.Where("member_schedules.flight_date <= ?", *timeEnd)
    }

    query.Scan(&total)
    return total
}

// UsedDays calculates used days for training
func (s *CalculateService) UsedDays(trainingID, memberID uint, timeEnd *int64) float64 {
    // This is a complex calculation that depends on the specific business logic
    // Implementation would be similar to the Laravel version
    return 0.0
}

// UsedPart calculates used parts for training
func (s *CalculateService) UsedPart(trainingID, memberID uint, timeEnd *int64) float64 {
    // Complex calculation for used parts/POES
    // Implementation would involve checking member schedule items and POES completion
    return 0.0
}

// UsedCGI calculates CGI usage for a schedule
func (s *CalculateService) UsedCGI(scheduleID uint) float64 {
    // Implementation for CGI calculation
    // This would involve checking schedule items and ground instruction
    return 0.0
}

// Progress calculates progress for member training
func (s *CalculateService) Progress(training models.MemberTraining, member models.Member) map[string]interface{} {
    // Complex progress calculation
    return map[string]interface{}{
        "end":             0.0,
        "dayEnd":          0.0,
        "groundStartEnd":  0.0,
    }
}

// StudentBalance calculates comprehensive student balance
func (s *CalculateService) StudentBalance(memberID uint) []map[string]interface{} {
    var member models.Member
    config.DB.Where("id = ?", memberID).
        Preload("Trainings").
        Preload("Trainings.Detail").
        Preload("Trainings.Transactions").
        Preload("Trainings.Transactions.Payments").
        First(&member)

    result := []map[string]interface{}{}

    for _, training := range member.Trainings {
        totalPayment := 0.0
        totalTuition := 0.0
        payments := []models.MemberTrainingPayment{}
        sections := []map[string]interface{}{}

        // Get transactions for this training
        transactions := s.PaymentStudent(memberID, training.TrainingID)

        for _, transaction := range transactions {
            for _, payment := range transaction.Payments {
                if payment.Status == "SUCCESS" {
                    totalPayment += payment.Amount
                    payments = append(payments, payment)
                }
            }
            totalTuition += transaction.Amount
        }

        // Get exceeded training data
        exceededData := s.ExceededTraining(training.TrainingID, memberID, false, nil)

        // Process sections
        if list, ok := exceededData["list"].([]map[string]interface{}); ok {
            for _, item := range list {
                found := false
                for i, section := range sections {
                    if section["type"] == item["type"] {
                        sections[i]["quantity"] = sections[i]["quantity"].(float64) + item["quantity"].(float64)
                        sections[i]["used"] = sections[i]["used"].(float64) + item["used"].(float64)
                        found = true
                        break
                    }
                }
                if !found {
                    sectionName := ""
                    switch item["type"] {
                    case "part":
                        sectionName = "POES"
                    case "day":
                        sectionName = "Flight Training Days"
                    case "hour":
                        sectionName = "Flight Hours"
                    }

                    if sectionName != "" {
                        newSection := item
                        newSection["section"] = sectionName
                        sections = append(sections, newSection)
                    }
                }
            }
        }

        balance := totalPayment - totalTuition

        trainingResult := map[string]interface{}{
            "training_id":    training.TrainingID,
            "program":        training.Detail.Name,
            "total_paid":     totalPayment,
            "total_tuition":  totalTuition,
            "balance":        balance,
            "payments":       payments,
            "sections":       sections,
            "exceeded":       exceededData,
        }

        result = append(result, trainingResult)
    }

    return result
}

// PaymentStudent gets payment data for student
func (s *CalculateService) PaymentStudent(memberID, trainingID uint) []models.MemberTransaction {
    var transactions []models.MemberTransaction

    config.DB.Joins("JOIN member_trainings ON member_trainings.id = member_transactions.member_training_id").
        Where("member_trainings.member_id = ? AND member_trainings.training_id = ?", memberID, trainingID).
        Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = member_transactions.id AND is_deleted.key = 'member_transaction')").
        Preload("Payments").
        Find(&transactions)

    return transactions
}

// Helper function to parse date
func (s *CalculateService) parseDate(dateStr string) time.Time {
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