package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/segmentio/kafka-go"
)

var (
	orderCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "orders_processed_total",
		Help: "The total number of processed orders",
	})
	jwtKey = []byte("my_secret_key")
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := c.GetHeader("Authorization")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) { return jwtKey, nil })
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func main() {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{"kafka:9092"},
		Topic:   "orders",
	})
	defer writer.Close()

	r := gin.Default()

	// Expose metrics for Prometheus
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	r.POST("/login", func(c *gin.Context) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user": "admin", "exp": time.Now().Add(time.Hour).Unix()})
		tokenString, _ := token.SignedString(jwtKey)
		c.JSON(http.StatusOK, gin.H{"token": tokenString})
	})

	r.POST("/orders", AuthMiddleware(), func(c *gin.Context) {
		var order map[string]interface{}
		if err := c.ShouldBindJSON(&order); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		orderBytes, _ := json.Marshal(order)
		writer.WriteMessages(context.Background(), kafka.Message{Value: orderBytes})

		orderCounter.Inc() // Increment Prometheus metric

		c.JSON(http.StatusAccepted, gin.H{"message": "Order secured and published"})
	})

	r.Run(":8080")
}
