package entities

import (
	"errors"
	"time"
)

type Schedule struct {
    ID           uint
    Title        string
    FlightDate   *int64
    Status       ScheduleStatus
    FlightType   FlightType
    MemberID     MemberID
    InstructorID *MemberID
    Member       *Member
    Instructor   *Member
    CreatedAt    time.Time
    UpdatedAt    time.Time
}


type ScheduleStatus string
type FlightType string

const (
	ScheduleStatusScheduled ScheduleStatus = "SCHEDULED"
	ScheduleStatusCompleted ScheduleStatus = "COMPLETED"
	ScheduleStatusCancelled ScheduleStatus = "CANCELLED"
	ScheduleStatusInProgress ScheduleStatus = "IN_PROGRESS"
)

const (
	FlightTypeFlight FlightType = "flight"
	FlightTypeSimulator FlightType = "ground"
)

// Domain metohds
func (s *Schedule) CanComplete() error {
	if s.Status == ScheduleStatusCompleted {
		return errors.New("schedule is already completed")
	}
	if s.Status == ScheduleStatusCancelled {
		return errors.New("cannot complete cancelled schedule")
	}
	return nil
}

func (s *Schedule) Complete() error {
	if s.Status == ScheduleStatusCompleted {
		return errors.New("cannot cancel completed schedule")
	}
	if s.Status == ScheduleStatusCancelled {
		return errors.New("schedule already cancelled")
	}
	s.Status = ScheduleStatusCancelled
	return nil
}