package worker

import (
	"weatherdojo/src/batch"
	"weatherdojo/src/context"
)

type WorkerService struct {
	CurrentBatchId string
	CurrentPage    int
	Batches        []Batch
}

type Batch struct {
	BatchId    string
	Count      int
	TotalPages int
	Page       int
	TotalItems int
	Data       []BatchData
}

// Horrible name but we're working here with what was given
type BatchData struct {
	Latitude          float64
	Longitude         float64
	Temperature       float64
	Humidity          float64
	PrecipitationRate float64
}

func CreateWorker() *WorkerService {
	return &WorkerService{
		CurrentBatchId: "",
		CurrentPage:    0,
		Batches:        []Batch{},
	}
}

func (worker *WorkerService) Start() {
	batches := batch.GetBatches()

	//data := batch.GetBatchData(batches)
	context := context.Instance()
	context.GetServiceUrl()
}
