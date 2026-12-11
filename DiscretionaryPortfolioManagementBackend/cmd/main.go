package main

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/routes"
	"os"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDatabase()
	initializers.AutoMigrate()
	initializers.SeedChartOfAccounts()
}	

func main(){

	port := os.Getenv("PORT")

	if port == ""{
		port = "8000"
	}
	router := gin.New()
	router.Use(gin.Logger())

	routes.AuthRoutes(router)

	router.GET("/health", func(c *gin.Context){
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// Protected routes group
	protected := router.Group("/api")
	routes.ClientOperationsRoutes(protected)
	
	router.Run(":" + port)
	
	
}