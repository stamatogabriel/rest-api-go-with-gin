package main

import (
	"github.com/stamatogabriel/api-go-gin/database"
	"github.com/stamatogabriel/api-go-gin/routes"
)

func main() {
	database.ConnectPostgresDatabase()
	routes.HandleRequests()
}
