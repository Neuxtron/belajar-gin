package main

import (
	"belajar-gin/configs"
	"belajar-gin/databases/connection"
	"belajar-gin/databases/migration"
	"belajar-gin/modules/bioskop"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func main() {
	defer connection.DBConnections.Close()

	configs.Initiator()
	connection.Initiator()
	migration.Initiator(connection.DBConnections)

	InitiateRouter()
}

func InitiateRouter() {
	router := gin.Default()
	api := router.Group("/api/v1")

	bioskop.Initiator(api)

	router.Run(viper.GetString("app.port"))
}
