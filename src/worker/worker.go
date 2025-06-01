package worker

import (
	"log"
	"time"
	"weatherdojo/src/batch"
	"weatherdojo/src/models"
)

type WorkerService struct {
	Runtime *models.Runtime
	Batches []models.Batch
}

func CreateWorker() *WorkerService {
	// TODO: Initialize the worker with data from the db
	return &WorkerService{
		Runtime: models.NewRuntime(),
		Batches: []models.Batch{},
	}
}

func (worker *WorkerService) findBatchById(batchId string) *models.Batch {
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
		worker.Runtime.UpdateCurrentBatchId(batchId)

		log.Printf("Processing batch: %s ", batchId)

		// First get metadatq
		currentBatch := worker.retryGetPage()

		log.Println("Processing batch:", batchId, "with", currentBatch.Metadata.TotalPages, "pages")

		b := models.Batch{
			BatchId:    batchId,
			Count:      currentBatch.Metadata.Count,
			TotalPages: currentBatch.Metadata.TotalPages,
			Data: 	 make([]models.BatchItem, currentBatch.Metadata.TotalItems),
		}

		repeat:
		log.Println("Processing page:", currentBatch.Metadata.Page, "with", len(currentBatch.Data), "items")
		for _, data := range currentBatch.Data {
			b.Data = append(b.Data, models.BatchItem{
				Latitude:          data.Latitude,
				Longitude:         data.Longitude,
				Temperature:       data.Temperature,
				Humidity:          data.Humidity,
				PrecipitationRate: data.PrecipitationRate,
			})
		}

		if currentBatch.Metadata.Page < currentBatch.Metadata.TotalPages {
			worker.Runtime.CurrentPage += 1
			currentBatch = worker.retryGetPage()
			log.Println("Processing page:", currentBatch.Metadata.Page, "with", len(currentBatch.Data), "items")
			goto repeat
		}

		worker.Batches = append(worker.Batches, b)
	}
}

func (worker *WorkerService) retryGetPage() *batch.Batch {
	if worker.Runtime.CurrentBatchId == nil {
		// This should never happen, but if it does, we need to handle it gracefully
		panic("CurrentBatchId is nil, cannot get batch data")
	}
retry:
	currentBatch, err := batch.GetBatchDataByIdAndPage(*worker.Runtime.CurrentBatchId, worker.Runtime.CurrentPage)
	if err != nil {
		log.Println("Error getting batch data:", err)
		log.Println("Retrying in 350ms...")
		time.Sleep(350 * time.Millisecond)
		goto retry
	}
	return currentBatch
}
