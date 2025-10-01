package handlers

import (
	"fmt"
	"net/http"
	"order-service/middleware"
	"shared/logger"
	"sync"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Order struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	ItemID string `json:"item_id"`
	// ProductID string    `json:"product_id"`
	// Quantity  int       `json:"quantity"`
	// Price     float64   `json:"price"`
	// Status    string    `json:"status"`
	// CreatedAt time.Time `json:"created_at"`
	// UpdatedAt time.Time `json:"updated_at"`
}

var (
	orders = []Order{}
	mu     sync.Mutex
	nextID = 1
)

func CreateOrder(c *gin.Context) {
	username, exists := c.MustGet(middleware.UserContextKey).(string)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var input struct {
		ItemID string `json:"item_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ItemID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item_id is required"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	order := Order{ID: fmt.Sprintf("%d", nextID), ItemID: input.ItemID, UserID: username}
	orders = append(orders, order)
	nextID++
	logger.WithContext(c.Request.Context()).Info("Order created successfully", zap.String("order", order.ID))
	c.JSON(http.StatusOK, order)
}

func ListOrders(c *gin.Context) {
	username, exists := c.MustGet(middleware.UserContextKey).(string)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var userOrders []Order
	mu.Lock()
	defer mu.Unlock()
	for _, order := range orders {
		if order.UserID == username {
			userOrders = append(userOrders, order)
		}
	}

	logger.WithContext(c.Request.Context()).Info("Orders listed successfully", zap.String("username", username))
	logger.WithContext(c.Request.Context()).Info("Orders listed successfully", zap.Any("orders", userOrders))
	c.JSON(http.StatusOK, userOrders)
}
