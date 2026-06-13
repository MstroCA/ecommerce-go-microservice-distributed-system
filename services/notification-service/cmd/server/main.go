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

	kafkaconsumer "github.com/ecommerce/notification-service/internal/infrastructure/kafka"
	"github.com/ecommerce/notification-service/internal/notification"
)

var Version = "dev"

func main() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()
	viper.SetDefault("SERVER_HOST", "0.0.0.0")
	viper.SetDefault("SERVER_PORT", 8086)
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("KAFKA_BROKERS", "localhost:29092")

	level, _ := zerolog.ParseLevel(viper.GetString("LOG_LEVEL"))
	zerolog.SetGlobalLevel(level)
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().
		Str("service", "notification-service").Str("version", Version).Logger()

	log.Info().Msg("starting notification-service")

	brokers := strings.Split(viper.GetString("KAFKA_BROKERS"), ",")
	notifHandler := notification.NewHandler()
	consumer := kafkaconsumer.NewConsumer(brokers, "notification-service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	topics := []string{
		"user.created",
		"order.created",
		"order.confirmed",
		"order.shipped",
		"order.delivered",
		"payment.completed",
	}

	consumer.ConsumeTopics(ctx, topics, func(topic string, payload map[string]interface{}) {
		log.Info().Str("topic", topic).Interface("payload", payload).Msg("received event")
		switch topic {
		case "user.created":
			email, _ := payload["email"].(string)
			name, _ := payload["first_name"].(string)
			id, _ := payload["user_id"].(string)
			notifHandler.OnUserCreated(id, email, name)
		case "order.created":
			orderID, _ := payload["order_id"].(string)
			email, _ := payload["user_email"].(string)
			notifHandler.OnOrderCreated(orderID, email, 0)
		case "order.shipped":
			orderID, _ := payload["order_id"].(string)
			email, _ := payload["user_email"].(string)
			tracking, _ := payload["tracking_code"].(string)
			notifHandler.OnOrderShipped(orderID, email, tracking)
		}
	})

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "notification-service"})
	})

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
	log.Info().Msg("notification-service stopped")
}
