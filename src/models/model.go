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
	Id                string `gorm:"primaryKey;index"`
	BatchId           string `gorm:"index"`
	Latitude          float64
	Longitude         float64
	Temperature       float64
	Humidity          float64
	PrecipitationRate float64
}

// This will only one record in it so I don't need to index it
type Runtime struct {
	CurrentBatchId *string
	CurrentPage    int
	TotalPages int
}

func NewRuntime() *Runtime {
	return &Runtime{
		CurrentBatchId: nil,
		CurrentPage:    0,
		TotalPages:    0,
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
