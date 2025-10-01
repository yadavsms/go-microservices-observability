package main

import (
	//"api-gateway/metrics"
	"api-gateway/proxy"
	//"api-gateway/tracing"
	"context"
	"log"
	"os"
	"shared/logger"
	"shared/metrics"
	"shared/tracing"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	logger.InitLogger("api-gateway", "development")
	logger.Info("Starting Api Gateway")
	serviceName := "api-gateway"
	jaegerURL := os.Getenv("JAEGER_URL")
	if jaegerURL == "" {
		jaegerURL = "localhost:4318"
	}

	// Initialize tracer
	tracer := tracing.InitTracer(context.Background(), serviceName, jaegerURL)
	defer tracer()

	// Initialize metrics
	metricsHandler, shutdownMetrics := metrics.InitMetrics()
	defer shutdownMetrics()

	// Downstream services
	orderServiceURL := os.Getenv("ORDER_SERVICE_URL")
	if orderServiceURL == "" {
		orderServiceURL = "http://localhost:8082"
	}
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}
	paymentServiceURL := os.Getenv("PAYMENT_SERVICE_URL")
	if paymentServiceURL == "" {
		paymentServiceURL = "http://localhost:8083"
	}

	// Initialize router
	router := gin.Default()

	// OpenTelemetry middleware
	router.Use(otelgin.Middleware(serviceName))

	// Auth routes
	router.POST("/auth/register", proxy.ReverseProxy(authServiceURL+"/register"))
	router.POST("/auth/login", proxy.ReverseProxy(authServiceURL+"/login"))
	router.POST("/auth/validate", proxy.ReverseProxy(authServiceURL+"/validate"))

	// Order routes
	router.POST("/orders", proxy.ReverseProxy(orderServiceURL+"/orders"))
	router.GET("/orders", proxy.ReverseProxy(orderServiceURL+"/orders"))

	// Payment routes
	router.POST("/payments", proxy.ReverseProxy(paymentServiceURL+"/payments"))

	// Prometheus endpoint for metrics
	router.GET("/metrics", gin.WrapH(metricsHandler))

	log.Println("Starting api gateway")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
