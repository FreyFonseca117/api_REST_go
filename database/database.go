package database

import (
	"api_rest_go/config"
	"api_rest_go/models"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect() {
	var err error
	dbConfig := config.GetDatabaseConfig()
	dsn := dbConfig.GetConnectionString()

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Log SQL queries
	})

	if err != nil {
		log.Fatal("Error connecting to MySQL: ", err)
	}

	fmt.Println("MySQL connected with GORM ✅")

	// Auto Migrate - crea las tablas automáticamente
	err = DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Error migrating database: ", err)
	}

	fmt.Println("Database migrated successfully ✅")
}
