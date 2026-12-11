package main

import (
	"go-api/config"
	"go-api/repository"
	"go-api/system"
)

func main() {
	// โหลดค่าตั้งต้นจาก .env ครั้งเดียวตอนเริ่มโปรแกรม
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	db, err := repository.NewDbConnection(cfg.DatabaseDSN())
	if err != nil {
		panic("Failed to connect to the database: " + err.Error())
	}

	system.StartServer(cfg, db)
}
