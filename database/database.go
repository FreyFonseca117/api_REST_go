package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() {
	var err error
	connStr := "root:password@tcp(127.0.0.1:3306)/myapi?parseTime=true"
	DB, err = sql.Open("mysql", connStr)
	if err != nil {
		log.Fatal("Error connecting to MySQL: ", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal("Cannot reach MySQL: ", err)
	}
	fmt.Println("MySQL connected ✅")
}
