package main

import (
	"log"
	"os"

	"subscription-management-system/database"
	"subscription-management-system/handlers"
	"subscription-management-system/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	if mode := os.Getenv("GIN_MODE"); mode != "" {
		gin.SetMode(mode)
	}

	r := gin.Default()
	registerRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}

func registerRoutes(r *gin.Engine) {
	// Публичные роуты (без токена)
	auth := r.Group("/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	// Защищённые роуты (нужен JWT токен)
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		// Users
		protected.POST("/users", handlers.CreateUser)
		protected.GET("/users", handlers.ListUsers)
		protected.GET("/users/:id", handlers.GetUserByID)
		protected.GET("/users/:id/subscriptions", handlers.GetActiveSubscriptions)

		// Plans
		protected.POST("/plans", handlers.CreatePlan)
		protected.GET("/plans", handlers.ListPlans)
		protected.DELETE("/plans/:id", handlers.DeletePlan)

		// Subscriptions
		protected.POST("/subscriptions", handlers.CreateSubscription)
		protected.PATCH("/subscriptions/:id/cancel", handlers.CancelSubscription)
		protected.GET("/subscriptions/:id/billing", handlers.GetBillingHistory)
	}
}
