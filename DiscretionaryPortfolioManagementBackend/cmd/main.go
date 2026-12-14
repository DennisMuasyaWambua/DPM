// Package main is the Discretionary Portfolio Management Backend API.
//
//go:generate swag init -g main.go -d ./,../handlers,../models,../helpers -o ../docs --outputTypes go,json,yaml
//
// @title                      Discretionary Portfolio Management Backend API
// @version                    1.0
// @description                API for managing clients, portfolios, fixed deposits, accruals, journal postings, and portfolio charges.
// @BasePath                   /
// @securityDefinitions.apikey ApiKeyAuth
// @in                         header
// @name                       Authorization
package main

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/routes"
	"os"
	"strings"
	"time"

	_ "DiscretionaryPortfolioManagementBackend/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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
	router.Use(gin.Recovery())

	allowedOrigins := []string{"http://localhost:3000", "http://localhost:3001"}
	if extra := os.Getenv("CORS_ALLOWED_ORIGINS"); extra != "" {
		allowedOrigins = strings.Split(extra, ",")
	}
	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	routes.AuthRoutes(router)

	router.GET("/health", func(c *gin.Context){
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// OpenAPI docs: served from docs/, regenerated from the @-annotations
	// above handlers by running `swag init -g cmd/main.go -o docs --outputTypes json,yaml`.
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Protected routes group
	protected := router.Group("/api")
	routes.ClientOperationsRoutes(protected)

	router.Run(":" + port)


}