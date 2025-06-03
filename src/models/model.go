package models

import (
	"time"
)

type Batch struct {
	BatchId      string `gorm:"primaryKey;index"`
	ForecastTime time.Time
	Count        int
	TotalPages   int
	TotalItems   int
	Data         []BatchItem `gorm:"foreignkey:BatchId"`
}

// Horrible name but we're working here with what was given
type BatchItem struct {
	BatchId           string `gorm:"index"`
	Latitude          float64
	Longitude         float64
	Temperature       float64
	Humidity          float64
	PrecipitationRate float64
	ForecastTime      *time.Time `gorm:"default:NULL"` // This is the time of the forecast, can be null
}

type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
	StatusCancelled  Status = "cancelled"
)

// This will only one record in it so I don't need to index it
type Runtime struct {
	CurrentBatchId *string
	CurrentPage    int
	TotalPages     int
	StartTime      *time.Time `gorm:"default:null"`
	EndTime        *time.Time `gorm:"default:null"`
	Status         Status     `gorm:"default:'pending'"` // Default status is pending
	ForecastTime   *time.Time `gorm:"default:NULL"`      // This is the time of the forecast, can be null
}

func NewRuntime() *Runtime {
	return &Runtime{
		CurrentBatchId: nil,
		CurrentPage:    0,
		TotalPages:     0,
	}
}

type BatchPreview struct {
	BatchId      string `gorm:"primaryKey;index"`
	ForecastTime time.Time
}

func (runtime *Runtime) UpdateCurrentBatchId(batchId string) {
	runtime.CurrentBatchId = &batchId
	runtime.CurrentPage = 0
}
