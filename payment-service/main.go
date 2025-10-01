package main

import (
	"context"
	"log"
	"os"
	"payment-service/handlers"
	"payment-service/jwt"
	"payment-service/middleware"
	"shared/logger"
	"shared/metrics"
	"shared/tracing"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	serviceName := "payment-service"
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

	logger.InitLogger("payment-service", "development")
	logger.Info("Starting Payment Service")

	r := gin.Default()

	// OpenTelemetry middleware
	r.Use(otelgin.Middleware(serviceName))

	// Prometheus endpoint for metrics
	r.GET("/metrics", gin.WrapH(metricsHandler))

	// Authenticated routes
	auth := r.Group("/", middleware.JwtAuthMiddleware())
	auth.POST("/payments", handlers.MakePayment)

	log.Println("Starting server on port 8083")
	if err := r.Run(":8083"); err != nil {
		log.Fatal(err)
	}
}
