package worker

import (
	"log"
	"time"
	"weatherdojo/src/batch"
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

func (worker *WorkerService) findBatchById(batchId string) *Batch {
	for _, batch := range worker.Batches {
		if batch.BatchId == batchId {
			return &batch
		}
	}
	return nil
}

func (worker *WorkerService) Start() {
	log.Println("Starting worker...")

	batches, _ := batch.GetBatches()

	for _, batchPreview := range batches {
		batchId := batchPreview.BatchId
		worker.CurrentBatchId = batchId

		log.Printf("Processing batch: %s ", batchId)

		// First get metadatq
		currentBatch := worker.RetryGetPage(worker.CurrentPage)

		log.Println("Processing batch:", batchId, "with", currentBatch.Metadata.TotalPages, "pages")

		b := Batch{
			BatchId:    batchId,
			Count:      currentBatch.Metadata.Count,
			TotalPages: currentBatch.Metadata.TotalPages,
			Data: 	 make([]BatchData, currentBatch.Metadata.TotalItems),
		}

		repeat:
		log.Println("Processing page:", currentBatch.Metadata.Page, "with", len(currentBatch.Data), "items")
		for _, data := range currentBatch.Data {
			b.Data = append(b.Data, BatchData{
				Latitude:          data.Latitude,
				Longitude:         data.Longitude,
				Temperature:       data.Temperature,
				Humidity:          data.Humidity,
				PrecipitationRate: data.PrecipitationRate,
			})
		}

		if currentBatch.Metadata.Page < currentBatch.Metadata.TotalPages {
			worker.CurrentPage += 1
			currentBatch = worker.RetryGetPage(worker.CurrentPage)
			log.Println("Processing page:", currentBatch.Metadata.Page, "with", len(currentBatch.Data), "items")
			goto repeat
		}

		worker.Batches = append(worker.Batches, b)
	}
}

func (worker *WorkerService) RetryGetPage(page int) *batch.Batch {
	retry:
	currentBatch, err := batch.GetBatchDataByIdAndPage(worker.CurrentBatchId, page)
	if err != nil {
		log.Println("Error getting batch data:", err)
		log.Println("Retrying in 350ms...")
		time.Sleep(350 * time.Millisecond)
		goto retry
	}
	return &currentBatch
}
