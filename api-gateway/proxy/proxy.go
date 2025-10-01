package proxy

import (
	"io"
	"net/http"
	"shared/logger"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

func ReverseProxy(targetBaseURL string) gin.HandlerFunc {

	return func(c *gin.Context) {
		targetURL := targetBaseURL + c.Param("path")
		method := c.Request.Method
		//headers := c.Request.Header
		body := c.Request.Body

		// Log trace ID for debugging
		span := trace.SpanFromContext(c.Request.Context())
		if span.SpanContext().HasTraceID() {
			logger.WithContext(c.Request.Context()).Info("API Gateway proxying request",
				zap.String("trace_id", span.SpanContext().TraceID().String()),
				zap.String("target_url", targetURL))
		}

		req, err := http.NewRequestWithContext(c.Request.Context(), method, targetURL, body)
		if err != nil {
			logger.WithContext(c.Request.Context()).Error("Error creating request", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		req.Header = c.Request.Header

		// Inject trace context into outgoing request headers
		otel.GetTextMapPropagator().Inject(c.Request.Context(), propagation.HeaderCarrier(req.Header))

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			logger.WithContext(c.Request.Context()).Error("Error sending request", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		c.Status(resp.StatusCode)
		for key, values := range resp.Header {
			for _, value := range values {
				c.Header(key, value)
			}
		}
		responseBody, _ := io.ReadAll(resp.Body)
		logger.WithContext(c.Request.Context()).Info("Response body", zap.String("responseBody", string(responseBody)))
		c.Writer.Write(responseBody)
	}
}
