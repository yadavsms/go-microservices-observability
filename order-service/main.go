package main

import (
	"context"
	"log"
	"order-service/handlers"
	"order-service/jwt"

	//"order-service/metrics"
	"order-service/middleware"
	//"order-service/tracing"
	"os"

	"shared/logger"
	"shared/metrics"
	"shared/tracing"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	logger.InitLogger("order-service", "development")
	logger.Info("Starting Order Service")

	serviceName := "order-service"
	jaegerURL := os.Getenv("JAEGER_URL")
	if jaegerURL == "" {
		jaegerURL = "localhost:4318"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "secret"
	}
	jwt.Init(jwtSecret)

	tracer := tracing.InitTracer(context.Background(), serviceName, jaegerURL)
	defer tracer()

	metricsHandler, shutdownMetrics := metrics.InitMetrics()
	defer shutdownMetrics()

	r := gin.Default()

	// OpenTelemetry middleware
	r.Use(otelgin.Middleware(serviceName))

	// Prometheus endpoint for metrics
	r.GET("/metrics", gin.WrapH(metricsHandler))

	// Authenticated routes
	auth := r.Group("/", middleware.JwtAuthMiddleware())
	auth.POST("/orders", handlers.CreateOrder)
	auth.GET("/orders", handlers.ListOrders)
	// Order routes
	// r.POST("/orders", handlers.CreateOrder)
	// r.GET("/orders", middleware.JwtAuthMiddleware(), handlers.ListOrders)

	log.Println("Starting server on port 8082")
	if err := r.Run(":8082"); err != nil {
		log.Fatal(err)
	}
}
