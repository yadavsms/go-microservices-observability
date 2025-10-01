package handlers

import (
	"math/rand"
	"net/http"
	"payment-service/middleware"
	"shared/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func MakePayment(c *gin.Context) {
	username, exists := c.MustGet(middleware.UserContextKey).(string)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}
	paymentID := generatePaymentID()
	logger.WithContext(c.Request.Context()).Info("Payment ID generated successfully", zap.String("paymentID", paymentID))
	c.JSON(http.StatusOK, gin.H{"paymentID": paymentID})
	logger.WithContext(c.Request.Context()).Info("Payment ID generated successfully", zap.String("paymentID", paymentID))
	logger.WithContext(c.Request.Context()).Info("Payment ID generated successfully", zap.String("username", username))

	logger.WithContext(c.Request.Context()).Info("Processing payment")
	time.Sleep(10 * time.Second)
	logger.WithContext(c.Request.Context()).Info("Payment processed successfully")

	c.JSON(http.StatusOK, gin.H{"message": "Payment processed successfully", "status": "success", "paymentID": paymentID})

}

func generatePaymentID() string {
	return time.Now().Format("20060102") + "-" + randSeq(6)
}

func randSeq(n int) string {
	letters := []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
