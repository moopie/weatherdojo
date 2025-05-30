package db

import (
	"weatherdojo/src/batch"
	"weatherdojo/src/context"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type WeatherData struct {
	BatchId     string
	City        string
	Temperature float64
	Humidity    float64
	WindSpeed   float64

	Description string
}

func connectDb() *gorm.DB {
	dsn := context.Instance().GetPostgresConnectionString()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	return db
}

func InitDb() *gorm.DB {
	db := connectDb()

	// Migrate the schema
	if err := db.AutoMigrate(
		&WeatherData{},
	); err != nil {
		panic("failed to migrate database: " + err.Error())
	}

	return db
}

func InsertWeatherData(db *gorm.DB, data batch.BatchData) {
	if err := db.Create(&data).Error; err != nil {
		panic("failed to insert weather data: " + err.Error())
	}
}

func InsertBatchMetadata(db *gorm.DB, batchId string, city string) {
	if err := db.Create(&WeatherData{
		BatchId: batchId,
		City:    city,
	}).Error; err != nil {
		panic("failed to insert batch metadata: " + err.Error())
	}
}
