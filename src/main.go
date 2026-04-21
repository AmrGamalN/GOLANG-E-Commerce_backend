package main

import (
	"fmt"
	"myapp/src/config"
	"myapp/src/internal/database"
	"myapp/src/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()
	port := config.GetEnv("PORT")
	dbUrl := config.GetEnv("DBUrl")

	database.Connect(config.Config{DBUrl: dbUrl})

	r := gin.Default()
	routes.SetupRouter(r)
	fmt.Println("Server is running on port " + port)
	r.Run(":" + port)
}
