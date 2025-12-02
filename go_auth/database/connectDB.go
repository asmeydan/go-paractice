package database

import (
	"fmt"
	"go_auth/model"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	dsn := "host=localhost user=postgres password=postgres dbname=auth_app port=5432 sslmode=disable"

	var err error
	var db *gorm.DB
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Veritabanı bağlantısı kurulamadı: ", err)
	}

	err = db.AutoMigrate(&model.User{})
	if err != nil {
		log.Fatal("Tablo olusturulamadi:", err)
	}
	fmt.Println("Veritabanı tabloları başarıyla migrate edildi!")

	return db
}

func CloseDB(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
