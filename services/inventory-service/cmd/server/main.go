package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"

	"github.com/ecommerce/inventory-service/internal/infrastructure/messaging/kafka"
)

var Version = "dev"

func main() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()
	viper.SetDefault("SERVER_HOST", "0.0.0.0")
	viper.SetDefault("SERVER_PORT", 8085)
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("KAFKA_BROKERS", "localhost:29092")

	level, _ := zerolog.ParseLevel(viper.GetString("LOG_LEVEL"))
	zerolog.SetGlobalLevel(level)
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().
		Str("service", "inventory-service").Str("version", Version).Logger()

	log.Info().Msg("starting inventory-service")

	brokers := strings.Split(viper.GetString("KAFKA_BROKERS"), ",")

	orderConsumer := kafka.NewConsumer(brokers, kafka.TopicOrderCreated, "inventory-service-orders")
	defer orderConsumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go orderConsumer.ConsumeOrderCreated(ctx, func(event kafka.OrderCreatedEvent) error {
		log.Info().Str("order_id", event.OrderID).Int("items", len(event.Items)).
			Msg("reserving stock for order")
		return nil
	})

	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "inventory-service"})
	})

	v1 := r.Group("/api/v1")
	{
		inv := v1.Group("/inventory")
		{
			inv.GET("/:product_id", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"product_id": c.Param("product_id"), "quantity": 100})
			})
			inv.PUT("/:product_id/stock", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"success": true})
			})
		}
	}

	addr := fmt.Sprintf("%s:%d", viper.GetString("SERVER_HOST"), viper.GetInt("SERVER_PORT"))
	srv := &http.Server{Addr: addr, Handler: r, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second}

	go func() {
		log.Info().Str("addr", addr).Msg("http server listening")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutCancel()
	_ = srv.Shutdown(shutCtx)
	log.Info().Msg("inventory-service stopped")
}
