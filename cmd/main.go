package main

import (
	"log"
	"os"

	"subscription-management-system/database"
	"subscription-management-system/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to database and run migrations
	database.Connect()

	// Set Gin mode from environment (default: debug)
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
	api := r.Group("")

	// ── Users ─────────────────────────────────────────────
	users := api.Group("/users")
	{
		users.POST("", handlers.CreateUser)                              // POST   /api/v1/users
		users.GET("", handlers.ListUsers)                                // GET    /api/v1/users
		users.GET("/:id", handlers.GetUserByID)                          // GET    /api/v1/users/:id
		users.GET("/:id/subscriptions", handlers.GetActiveSubscriptions) // GET /api/v1/users/:id/subscriptions
	}

	// ── Plans ─────────────────────────────────────────────
	plans := api.Group("/plans")
	{
		plans.POST("", handlers.CreatePlan)       // POST   /api/v1/plans
		plans.GET("", handlers.ListPlans)         // GET    /api/v1/plans
		plans.DELETE("/:id", handlers.DeletePlan) // DELETE /api/v1/plans/:id
	}

	// ── Subscriptions ──────────────────────────────────────
	subscriptions := api.Group("/subscriptions")
	{
		subscriptions.POST("", handlers.CreateSubscription)             // POST  /api/v1/subscriptions
		subscriptions.PATCH("/:id/cancel", handlers.CancelSubscription) // PATCH /api/v1/subscriptions/:id/cancel
		subscriptions.GET("/:id/billing", handlers.GetBillingHistory)   // GET   /api/v1/subscriptions/:id/billing
	}
}
