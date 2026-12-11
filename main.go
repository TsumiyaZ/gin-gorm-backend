package main

import (
	"go-api/repository"
	"go-api/system"
)

func main() {
	_, err := repository.NewDbConnection()
	if err != nil {
		panic("Failed to connect to the database: " + err.Error())
	}

	system.StartServer()
}
