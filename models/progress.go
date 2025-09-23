package models

import (
	"go-admin14dp/config"
	"time"
)

type MemberProgress struct {
    BaseModel
    Name        string  `json:"name"`
    URL         string  `json:"url"`
    Type        string  `json:"type"`
    Start       float64 `json:"start"`
    End         float64 `json:"end"`
    DataID      uint    `json:"data_id"`
    DayStart    float64 `json:"day_start"`
    DayEnd      float64 `json:"day_end"`
    GroundStart float64 `json:"ground_start"`
    GroundEnd   float64 `json:"ground_end"`
}

func (MemberProgress) TableName() string {
    return "member_progress"
}

func CreateProgress(name, url, progressType string, start, end float64, dataID uint, dayStart, dayEnd, groundStart, groundEnd float64) error {
    progress := MemberProgress{
        BaseModel: BaseModel{
            CreatedAt: time.Now(),
            UpdatedAt: time.Now(),
        },
        Name:        name,
        URL:         url,
        Type:        progressType,
        Start:       start,
        End:         end,
        DataID:      dataID,
        DayStart:    dayStart,
        DayEnd:      dayEnd,
        GroundStart: groundStart,
        GroundEnd:   groundEnd,
    }
    return config.DB.Create(&progress).Error
}