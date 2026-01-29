package storage

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDBConnection(host, user, password, dbname, port string) (*gorm.DB, error) {
	var db *gorm.DB
	var err error
	counts := 6

	for i := 1; i <= counts; i++ {
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", host, user, password, dbname, port)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
		if err == nil {
			return db, nil
		}
		log.Printf("failed to connect to DB (attempt: %d/%d)", i, counts)
		time.Sleep(1 * time.Second)
	}
	return nil, err
}
