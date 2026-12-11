package repository

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

// NewDbConnection เปิดการเชื่อมต่อฐานข้อมูลด้วย GORM
// รับ DSN ที่ประกอบมาจาก config เพื่อไม่ให้ repository ต้องรู้จักไฟล์ .env
func NewDbConnection(dsn string) (*gorm.DB, error) {
	// ป้องกันไม่ให้ต่อซ้ำๆ หากเชื่อมต่อไว้แล้ว
	if db == nil {
		database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			return nil, err
		}
		log.Println("Database connected successfully")
		db = database
	}
	return db, nil
}
