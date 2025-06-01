package db

import (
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

func InsertBatch(batch models.Batch) (error) {
	db := connectDb()

	// Insert the batch
	if err := db.Create(&batch).Error; err != nil {
		return err
	}

	return nil
}

func InsertBatchItem(batchItem models.BatchItem) error {
	db := connectDb()

	// Insert the batch item
	if err := db.Create(&batchItem).Error; err != nil {
		return err
	}

	return nil
}
