package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/vaibhav8997/clothes-commerce/services/api/internal/config"
)

func Connect(cfg config.Config) *sql.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	//simple retry loop
	//mysql container may not be ready instantly

	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			log.Println("Successflly conncted to MySQL")
			return db
		}
		log.Println("Waiting for MySQL to be ready....retrying")
		time.Sleep(2 * time.Second)
	}

	log.Fatal("DB ping failed after retries")
	return nil
}
