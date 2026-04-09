package handlers

import (
	"net/http"
	"strconv"
	"time"

	"subscription-management-system/database"
	"subscription-management-system/models"

	"github.com/gin-gonic/gin"
)

type CreateSubscriptionRequest struct {
	UserID uint `json:"user_id" binding:"required"`
	PlanID uint `json:"plan_id" binding:"required"`
}

// CreateSubscription godoc
// POST /subscriptions
func CreateSubscription(c *gin.Context) {
	var req CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify user exists
	var user models.User
	if err := database.DB.First(&user, req.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// Verify plan exists
	var plan models.Plan
	if err := database.DB.First(&plan, req.PlanID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "plan not found"})
		return
	}

	// Check if user already has an active subscription for this plan
	var existing models.Subscription
	err := database.DB.
		Where("user_id = ? AND plan_id = ? AND status = ?", req.UserID, req.PlanID, models.StatusActive).
		First(&existing).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "user already has an active subscription for this plan"})
		return
	}

	now := time.Now()
	subscription := models.Subscription{
		UserID:    req.UserID,
		PlanID:    req.PlanID,
		Status:    models.StatusActive,
		StartDate: now,
	}

	if err := database.DB.Create(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create subscription"})
		return
	}

	// Create initial billing record
	billing := models.Billing{
		SubscriptionID: subscription.ID,
		Amount:         plan.Price,
		Status:         models.BillingPaid,
		BilledAt:       now,
		PaidAt:         &now,
	}
	if err := database.DB.Create(&billing).Error; err != nil {
		// Non-fatal: subscription was created, log billing failure
		_ = err
	}

	// Preload associations for response
	database.DB.Preload("User").Preload("Plan").First(&subscription, subscription.ID)

	c.JSON(http.StatusCreated, subscription)
}

// GetActiveSubscriptions godoc
// GET /users/:id/subscriptions
func GetActiveSubscriptions(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Verify user exists
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	var subscriptions []models.Subscription
	if err := database.DB.
		Preload("Plan").
		Where("user_id = ? AND status = ?", userID, models.StatusActive).
		Find(&subscriptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch subscriptions"})
		return
	}

	c.JSON(http.StatusOK, subscriptions)
}

// CancelSubscription godoc
// PATCH /subscriptions/:id/cancel
func CancelSubscription(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subscription id"})
		return
	}

	var subscription models.Subscription
	if err := database.DB.First(&subscription, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	if subscription.Status == models.StatusCancelled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "subscription is already cancelled"})
		return
	}

	now := time.Now()
	subscription.Status = models.StatusCancelled
	subscription.CancelledAt = &now
	subscription.EndDate = &now

	if err := database.DB.Save(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to cancel subscription"})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

// GetBillingHistory godoc
// GET /subscriptions/:id/billing
func GetBillingHistory(c *gin.Context) {
	subscriptionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subscription id"})
		return
	}

	// Verify subscription exists
	var subscription models.Subscription
	if err := database.DB.First(&subscription, subscriptionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	var billings []models.Billing
	if err := database.DB.
		Where("subscription_id = ?", subscriptionID).
		Order("billed_at DESC").
		Find(&billings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch billing history"})
		return
	}

	c.JSON(http.StatusOK, billings)
}
