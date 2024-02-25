package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var DBerr error

func DBConnect() *gorm.DB {
	log.Println("connecting to the database")
	dsn := "host=timescaledb user=postgres password=postgres dbname=postgres port=5432 sslmode=disable"
	DB, DBerr = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if DBerr != nil {
		panic("Failed to connect database " + DBerr.Error() + "\n")
	}
	return DB
}

func GetDB() *gorm.DB {
	return DB
}

func Init() {
	DBConnect()
}
