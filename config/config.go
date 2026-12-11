package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config เก็บค่าตั้งต้นทั้งหมดที่อ่านจากไฟล์ .env
type Config struct {
	ServerPort string
	GinMode    string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

// Load โหลด .env ครั้งเดียวตอนเริ่มโปรแกรม แล้วคืนค่า Config
func Load() (Config, error) {
	// โหลด Environment Variables จากไฟล์ .env
	err := godotenv.Load()
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		ServerPort: os.Getenv("SERVER_PORT"),
		GinMode:    os.Getenv("GIN_MODE"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
	}

	// ถ้าไม่ได้ตั้งพอร์ตไว้ ให้ใช้ 8080
	if cfg.ServerPort == "" {
		cfg.ServerPort = "8080"
	}

	return cfg, nil
}

// DatabaseDSN ประกอบ connection string สำหรับ PostgreSQL
func (c Config) DatabaseDSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Bangkok",
		c.DBHost, c.DBUser, c.DBPassword, c.DBName, c.DBPort,
	)
}
