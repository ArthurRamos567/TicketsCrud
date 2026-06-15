package pkg

import (
	"fmt"
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	db       *gorm.DB
	validate *validator.Validate
)

// Init initializes the database connection, runs GORM AutoMigrate, and sets up validation.
func Init(dsn string) error {
	var err error
	validate = validator.New()

	log.Printf("Connecting to database...")
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}



	return nil
}

// getEnv retrieves environment variables with a default fallback.
func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

// GetDB returns the package's GORM DB instance, useful for testing.
func GetDB() *gorm.DB {
	return db
}

