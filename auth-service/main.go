package main

import (
	"auth-service/handlers"
	"auth-service/jwt"

	// "auth-service/metrics"
	"auth-service/middleware"
	// "auth-service/tracing"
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
	logger.InitLogger("auth-service", "development")
	logger.Info("Starting Auth Service")
	servicename := "auth-service"
	jaegerurl := os.Getenv("JAEGER_URL")
	if jaegerurl == "" {
		jaegerurl = "localhost:4318"
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "secret"
	}
	jwt.Init(jwtSecret)

	tracer := tracing.InitTracer(context.Background(), servicename, jaegerurl)
	defer tracer()

	metricsHandler, shutdownMetrics := metrics.InitMetrics()
	defer shutdownMetrics()

	r := gin.Default()

	// OpenTelemetry middleware
	r.Use(otelgin.Middleware(servicename))

	// Prometheus endpoint for metrics
	r.GET("/metrics", gin.WrapH(metricsHandler))

	// Auth routes
	r.POST("/register", handlers.RegisterUser)
	r.POST("/login", handlers.LoginUser)
	r.GET("/validate", middleware.AuthMiddleware(), handlers.ValidateToken)

	log.Println("Starting server on port 8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatal(err)
	}
}
