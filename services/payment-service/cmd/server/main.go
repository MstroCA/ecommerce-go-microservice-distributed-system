package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

var Version = "dev"

func main() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()
	viper.SetDefault("SERVER_HOST", "0.0.0.0")
	viper.SetDefault("SERVER_PORT", 8084)
	viper.SetDefault("LOG_LEVEL", "debug")

	level, _ := zerolog.ParseLevel(viper.GetString("LOG_LEVEL"))
	zerolog.SetGlobalLevel(level)
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().
		Str("service", "payment-service").Str("version", Version).Logger()

	log.Info().Msg("starting payment-service")

	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "payment-service"})
	})

	v1 := r.Group("/api/v1")
	{
		payments := v1.Group("/payments")
		{
			payments.POST("", func(c *gin.Context) {
				c.JSON(http.StatusCreated, gin.H{"success": true, "message": "payment initiated"})
			})
			payments.GET("/:id", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"success": true, "payment_id": c.Param("id")})
			})
			payments.POST("/:id/refund", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"success": true, "message": "refund initiated"})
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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Info().Msg("payment-service stopped")
}
