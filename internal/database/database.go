package database

import (
	"fmt"
	"log"
	"time"

	"mampu-digital-wallet/internal/config"
	"mampu-digital-wallet/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) *gorm.DB {
	var db *gorm.DB
	var err error

	for i := 1; i <= 10; i++ {
		db, err = gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("attempt %d: failed to connect to database: %v", i, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("failed to connect to database after retries: ", err)
	}

	fmt.Println("connected to database")
	return db
}

func Migrate(db *gorm.DB) {
	if err := db.AutoMigrate(&model.User{}, &model.Wallet{}); err != nil {
		log.Fatal("failed to migrate database: ", err)
	}
	fmt.Println("database migrated")
}
