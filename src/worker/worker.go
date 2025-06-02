package worker

import (
	"log"
	"time"
	"weatherdojo/src/batch"
	"weatherdojo/src/db"
	"weatherdojo/src/models"
)

type WorkerService struct {
	Runtime *models.Runtime
	Batches []models.Batch
}

func CreateWorker() *WorkerService {
	runtime, err := db.CreateOrFindRuntime()
	if err != nil {
		log.Fatal("Error creating or finding runtime:", err)
		panic("Unreachable error: " + err.Error())
	}

	return &WorkerService{
		Runtime: runtime,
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
	log.Println("Got", len(batches), "batches")
	bPreview := make([]models.BatchPreview, len(batches))
	for i, bprev := range batches {
		bPreview[i] = models.BatchPreview{
			BatchId:      bprev.BatchId,
			ForecastTime: bprev.ForecastTime,
		}
	}

	for _, batchPreview := range bPreview {
		batchId := batchPreview.BatchId
		worker.Runtime.UpdateCurrentBatchId(batchId)
		runtime, err := db.UpdateRuntime(worker.Runtime, batchId)
		if err != nil {
			log.Fatal("Error updating runtime with batch ID:", batchId, "Error:", err)
			panic("Unreachable error: " + err.Error())
		}
		worker.Runtime = runtime

		log.Printf("Processing batch: %s ", batchId)

		var b *models.Batch
		b, err = db.GetBatchById(batchId)
		if err != nil {
			log.Fatal("Error getting batch by ID:", err)
			panic("Unreachable error: " + err.Error())
		}

		// First get metadatq
		repeat:
		currentBatch := worker.retryGetPage()
		if currentBatch == nil {
			continue
		}

		if worker.Runtime.CurrentPage == 0 {
			// New runtime, update the batch metadata
			db.UpdateBatch(&models.Batch{
				BatchId:      batchId,
				ForecastTime: batchPreview.ForecastTime,
				Count:        currentBatch.Metadata.Count,
				TotalPages:   currentBatch.Metadata.TotalPages,
				TotalItems:   currentBatch.Metadata.TotalItems,
			})
		}

		if worker.Runtime.TotalPages == 0 {
			worker.Runtime.TotalPages = currentBatch.Metadata.TotalPages
		}

		log.Println("Processing page:", currentBatch.Metadata.Page, "with", len(currentBatch.Data), "items")
		for _, data := range currentBatch.Data {
			b.Data = append(b.Data, models.BatchItem{
				BatchId:           batchId,
				Latitude:          data.Latitude,
				Longitude:         data.Longitude,
				Temperature:       data.Temperature,
				Humidity:          data.Humidity,
				PrecipitationRate: data.PrecipitationRate,
			})
		}

		err = db.InsertBatchItems(b.Data)
		if err != nil {
			log.Fatal("Error inserting batch items:", err)
		}

		_, err = db.UpdateRuntime(worker.Runtime, batchId)
		if err != nil {
			log.Fatal("Error updating runtime", worker.Runtime.CurrentBatchId, "with current page:", worker.Runtime.CurrentPage, "Error:", err)
		}

		if currentBatch.Metadata.Page < currentBatch.Metadata.TotalPages {
			worker.Runtime.CurrentPage += 1
			goto repeat
		}

		worker.Batches = append(worker.Batches, *b)
	}
}

func (worker *WorkerService) retryGetPage() *batch.Batch {

	if worker.Runtime.CurrentBatchId == nil {
		// This should never happen, but if it does, we need to handle it gracefully
		log.Fatal("CurrentBatchId is nil, cannot get batch data")
		panic("CurrentBatchId is nil, cannot get batch data")
	}
retry:
	currentBatch, err := batch.GetBatchDataByIdAndPage(*worker.Runtime.CurrentBatchId, worker.Runtime.CurrentPage)
	if err != nil {
		if err.Error() == "404 Not Found" {
			log.Fatal("Batch data not found for ID: ", *worker.Runtime.CurrentBatchId, " and page: ", worker.Runtime.CurrentPage)
			return nil
		}
		log.Println("Error getting batch data:", err)
		log.Println("Retrying in 350ms...")
		time.Sleep(350 * time.Millisecond)
		goto retry
	}
	return currentBatch
}
