package repository

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func NewDbConnection() (*gorm.DB, error) {
	// ป้องกันไม่ให้ต่อซ้ำๆ หากเชื่อมต่อไว้แล้ว
	if db == nil {
		// โหลดค่าจาก .env เพื่อความปลอดภัย
		err := godotenv.Load()
		if err != nil {
			panic("Error loading .env file")
		}

		// นำค่าจริงใน .env ไปเปลี่ยนใส่ใน DSN format template
		dsn := "host=DB_HOST user=DB_USER password=DB_PASSWORD dbname=DB_NAME port=DB_PORT sslmode=disable TimeZone=Asia/Bangkok"
		dsn = strings.Replace(dsn, "DB_USER", os.Getenv("DB_USER"), 1)
		dsn = strings.Replace(dsn, "DB_PASSWORD", os.Getenv("DB_PASSWORD"), 1)
		dsn = strings.Replace(dsn, "DB_HOST", os.Getenv("DB_HOST"), 1)
		dsn = strings.Replace(dsn, "DB_PORT", os.Getenv("DB_PORT"), 1)
		dsn = strings.Replace(dsn, "DB_NAME", os.Getenv("DB_NAME"), 1)
		log.Println(dsn)

		// เปิดการเชื่อมต่อด้วย GORM
		database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			return nil, err
		}
		log.Println("Database connected successfully")
		db = database
	}
	return db, nil
}
