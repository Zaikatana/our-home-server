package db

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB
var err error

const ProdEnvironment = "production"

func InitPostgresDb() {
	err = godotenv.Load(".env")

	if os.Getenv("ENVIRONMENT") != ProdEnvironment && err != nil {
		log.Fatal("Error loading .env file", err)
	}

	var (
		host       = os.Getenv("DB_HOST")
		port       = os.Getenv("DB_PORT")
		dbUser     = os.Getenv("DB_USER")
		dbName     = os.Getenv("DB_NAME")
		dbPassword = os.Getenv("DB_PASSWORD")
	)

	dsm := fmt.Sprintf("host = %s port=%s user=%s dbname=%s password=%s sslmode=disable", host, port, dbUser, dbName, dbPassword)

	db, err = gorm.Open(postgres.Open(dsm), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// Register the many2many join table before migrating so the join table is
	// created with the correct schema, and so transaction/owner queries work.
	db.SetupJoinTable(&Transaction{}, "Owners", &TransactionOwner{})

	if err := RunMigrations(db); err != nil {
		log.Fatal(err)
	}

	if err := Seed(db); err != nil {
		log.Fatal(err)
	}
}
