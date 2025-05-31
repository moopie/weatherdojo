package batch

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
	"weatherdojo/src/context"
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

func GetBatches() ([]BatchPreview, error) {
	// This function would typically fetch batches from a database or an API
	url := os.Getenv("SERVICE_URL")
	res, err := http.Get(url + "/batches")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, errors.New("Failed to fetch batches: " + res.Status)
	}

	var result []BatchPreview
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	fmt.Println("response: ", result)

	return result, nil
}

func GetBatchDataByIdAndPage(batchId string, page int) (Batch, error) {
	context := context.Instance()
	url := context.GetServiceUrl()
	res, err := http.Get(fmt.Sprintf("%s/batches/%s?page=%d", url, batchId, page))
	if err != nil {
		return Batch{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Batch{}, errors.New("Failed to fetch batch data: " + res.Status)
	}

	var result Batch
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return Batch{}, err
	}

	return result, nil
}
