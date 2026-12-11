package main

import (
	"go-api/model/query"
	"go-api/repository"
	"go-api/system"
)

func main() {
	db, err := repository.NewDbConnection()
	if err != nil {
		panic("Failed to connect to the database: " + err.Error())
	}

	query.SetDefault(db)

	system.StartServer()
}
