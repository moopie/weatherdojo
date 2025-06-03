package db

import (
	"log"
	"time"
	"weatherdojo/src/context"
	"weatherdojo/src/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var _db *gorm.DB

func connectDb() *gorm.DB {
	if _db != nil {
		return _db
	}
	dsn := context.Instance().GetPostgresConnectionString()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	_db = db
	return _db
}

func InitDb() {
	db := connectDb()

	// Migrate the schema
	if err := db.AutoMigrate(
		&models.Batch{},
		&models.BatchItem{},
		&models.Runtime{},
	); err != nil {
		panic("failed to migrate database: " + err.Error())
	}
}

func CreateOrFindRuntime() (*models.Runtime, error) {
	db := connectDb()

	var runtime models.Runtime
	// Try to find the runtime
	if err := db.First(&runtime).Error; err != nil {
		if err.Error() == "record not found" {
			// If not found, create a new one
			runtime = models.Runtime{
				CurrentBatchId: nil, // No batch ID initially
				CurrentPage:    0,   // Start at page 0
			}
			if err := db.Create(&runtime).Error; err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	return &runtime, nil
}

func CreateRuntime(batchId string, forecastTime time.Time) (*models.Runtime, error) {
	db := connectDb()

	var dbRuntime models.Runtime
	// Create a new runtime with the given batch ID and forecast time
	runtime := models.Runtime{
		CurrentBatchId: &batchId,
		CurrentPage:    0, // Start
		Status:         models.StatusPending,
	}

	if err := db.Where("current_batch_id = ?", batchId).FirstOrCreate(&dbRuntime, runtime).Error; err != nil {
		return nil, err
	}
	return &dbRuntime, nil
}

func GetRuntime(batchId string) (*models.Runtime, error) {
	db := connectDb()

	var runtime models.Runtime
	// Find the runtime by batch ID
	if err := db.First(&runtime, "current_batch_id = ?", batchId).Error; err != nil {
		return nil, err
	}

	return &runtime, nil
}

func GetAllRuntimes() ([]models.Runtime, error) {
	db := connectDb()
	var runtimes []models.Runtime
	if err := db.Find(&runtimes).Error; err != nil {
		return nil, err
	}
	return runtimes, nil
}

func UpdateRuntime(runtime *models.Runtime, batchId string) (*models.Runtime, error) {
	db := connectDb()

	// Get first runtime record
	var dbRuntime models.Runtime
	if err := db.FirstOrCreate(&dbRuntime, models.Runtime{
		CurrentBatchId: runtime.CurrentBatchId,
		CurrentPage:    0,
		TotalPages:     0,
	}).Error; err != nil {
		return nil, err
	}

	dbRuntime.CurrentBatchId = &batchId
	dbRuntime.CurrentPage = runtime.CurrentPage
	dbRuntime.TotalPages = runtime.TotalPages
	dbRuntime.StartTime = runtime.StartTime
	dbRuntime.EndTime = runtime.EndTime
	dbRuntime.Status = runtime.Status
	dbRuntime.ForecastTime = runtime.ForecastTime

	err := db.Model(&models.Runtime{}).Where("current_batch_id = ?", dbRuntime.CurrentBatchId).Updates(dbRuntime).Error
	if err != nil {
		return nil, err
	}

	return &dbRuntime, nil
}

func InsertOrUpdateBatchPreviews(batches []models.BatchPreview) error {
	db := connectDb()
	batchList := make([]models.Batch, len(batches))

	for i, batch := range batches {
		var dbBatch models.Batch
		log.Println("Inserting or updating batch preview:", batch.BatchId)
		err := db.FirstOrCreate(&dbBatch, "batch_id = ?", batch.BatchId).Error
		if err != nil {
			return err
		}
		batchList[i] = dbBatch
	}

	return nil
}

func GetBatchById(batchId string) (*models.Batch, error) {
	db := connectDb()

	var batch models.Batch

	if err := db.Where("batch_id = ?", batchId).FirstOrCreate(&batch, &models.Batch{
		BatchId: batchId,
	}).Error; err != nil {
		return nil, err
	}

	return &batch, nil
}

func UpdateBatch(batch *models.Batch) error {
	db := connectDb()

	// Update the batch metadata
	if err := db.Model(&models.Batch{}).Where("batch_id = ?", batch.BatchId).Updates(batch).Error; err != nil {
		return err
	}

	return nil
}

func InsertBatch(batch *models.Batch) error {
	db := connectDb()

	// Insert the batch
	if err := db.Create(batch).Error; err != nil {
		return err
	}

	return nil
}

func InsertBatchItems(batchItems []models.BatchItem) error {
	db := connectDb()

	// Insert the batch item
	if err := db.CreateInBatches(&batchItems, 500).Error; err != nil {
		return err
	}

	return nil
}

func GetWeatherData(lan, lat float64) ([]models.WeatherData, error) {
	db := connectDb()

	var items []models.BatchItem
	if err := db.Where("latitude = ? AND longitude = ?", lat, lan).Find(&items).Error; err != nil {
		return nil, err
	}

	var weatherData []models.WeatherData
	for _, item := range items {
		weatherData = append(weatherData, models.WeatherData{
			ForecastTime:      *item.ForecastTime,
			Temperature:       item.Temperature,
			Humidity:          item.Humidity,
			PrecipitationRate: item.PrecipitationRate,
		})
	}
	return weatherData, nil
}

func GetWeatherSummary(lan, lat float64) (models.WeatherSummary, error) {
	db := connectDb()

	var items []models.BatchItem
	if err := db.Where("latitude = ? AND longitude = ?", lat, lan).Find(&items).Error; err != nil {
		return models.WeatherSummary{}, err
	}
	var min, max, avg models.WeatherSummaryItem
	if len(items) == 0 {
		return models.WeatherSummary{}, nil // No data available
	}
	for _, item := range items {
		if item.Temperature < min.Temperature || min.Temperature == 0 {
			min.Temperature = item.Temperature
		}
		if item.Humidity < min.Humidity || min.Humidity == 0 {
			min.Humidity = item.Humidity
		}
		if item.PrecipitationRate < min.PrecipitationRate || min.PrecipitationRate == 0 {
			min.PrecipitationRate = item.PrecipitationRate
		}

		if item.Temperature > max.Temperature {
			max.Temperature = item.Temperature
		}
		if item.Humidity > max.Humidity {
			max.Humidity = item.Humidity
		}
		if item.PrecipitationRate > max.PrecipitationRate {
			max.PrecipitationRate = item.PrecipitationRate
		}

		avg.Temperature += item.Temperature
		avg.Humidity += item.Humidity
		avg.PrecipitationRate += item.PrecipitationRate
	}
	avg.Temperature /= float64(len(items))
	avg.Humidity /= float64(len(items))
	avg.PrecipitationRate /= float64(len(items))
	return models.WeatherSummary{
		Min: min,
		Max: max,
		Avg: avg,
	}, nil
}
