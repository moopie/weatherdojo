package batch

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type BatchPreview struct {
	BatchId      string    `json:"batch_id"`
	ForecastTime time.Time `json:"forecast_time"`
}

type Batch struct {
	Metadata BatchMetadata `json:"metadata"`
	Data     []BatchData   `json:"data"`
}

type BatchMetadata struct {
	BatchId    string `json:"batch_id"`
	Count      int    `json:"count"`
	TotalPages int    `json:"total_pages"`
	Page       int    `json:"page"`
	TotalItems int    `json:"total_items"`
}

// Horrible name but we're working here with what was given
type BatchData struct {
	Latitude          float64 `json:"latitude"`
	Longitude         float64 `json:"longitude"`
	Temperature       float64 `json:"temperature"`
	Humidity          float64 `json:"humidity"`
	PrecipitationRate float64 `json:"precipitation_rate"`
}

func GetBatches() []BatchPreview {
	// This function would typically fetch batches from a database or an API
	url := os.Getenv("SERVICE_URL")
	res, err := http.Get(url + "/batches")
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		panic("Failed to fetch batches: " + res.Status)
	}

	var result []BatchPreview
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		panic("Failed to decode response: " + err.Error())
	}

	fmt.Println("response: ", result)

	return result
}

func GetBatchData(batches []BatchPreview) Batch {
	// This function would typically fetch batch data from a database or an API
	url := os.Getenv("SERVICE_URL")

	for _, batch := range batches {
		res, err := http.Get(fmt.Sprintf("%s/batches/%s", url, batch.BatchId))
		if err != nil {
			panic(err)
		}
		defer res.Body.Close()

		// TODO: Add retry logic here
		if res.StatusCode != http.StatusOK {
			panic("Failed to fetch batch data: " + res.Status)
		}

		var result Batch
		err = json.NewDecoder(res.Body).Decode(&result)
		if err != nil {
			panic("Failed to decode response: " + err.Error())
		}

		fmt.Println("response: ", result)

		return result
	}

	return Batch{}
}
