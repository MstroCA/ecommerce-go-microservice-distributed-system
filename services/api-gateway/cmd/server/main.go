package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"

	"github.com/ecommerce/api-gateway/internal/middleware"
	"github.com/ecommerce/api-gateway/internal/proxy"
)

var Version = "dev"

func main() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()

	viper.SetDefault("SERVER_HOST", "0.0.0.0")
	viper.SetDefault("SERVER_PORT", 8080)
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("JWT_SECRET", "change-me-in-production")
	viper.SetDefault("USER_SERVICE_URL", "http://user-service:8081")
	viper.SetDefault("PRODUCT_SERVICE_URL", "http://product-service:8082")
	viper.SetDefault("ORDER_SERVICE_URL", "http://order-service:8083")
	viper.SetDefault("PAYMENT_SERVICE_URL", "http://payment-service:8084")
	viper.SetDefault("INVENTORY_SERVICE_URL", "http://inventory-service:8085")

	level, _ := zerolog.ParseLevel(viper.GetString("LOG_LEVEL"))
	zerolog.SetGlobalLevel(level)
	if viper.GetString("LOG_FORMAT") == "pretty" {
		log.Logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Timestamp().
			Str("service", "api-gateway").Str("version", Version).Logger()
	} else {
		log.Logger = zerolog.New(os.Stdout).With().Timestamp().
			Str("service", "api-gateway").Str("version", Version).Logger()
	}

	log.Info().Msg("starting api-gateway")

	services := []proxy.ServiceConfig{
		{Name: "user-service", URL: viper.GetString("USER_SERVICE_URL")},
		{Name: "product-service", URL: viper.GetString("PRODUCT_SERVICE_URL")},
		{Name: "order-service", URL: viper.GetString("ORDER_SERVICE_URL")},
		{Name: "payment-service", URL: viper.GetString("PAYMENT_SERVICE_URL")},
		{Name: "inventory-service", URL: viper.GetString("INVENTORY_SERVICE_URL")},
	}

	rp := proxy.NewReverseProxy(services)
	jwtSecret := viper.GetString("JWT_SECRET")

	gin.SetMode(viper.GetString("GIN_MODE"))
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.RateLimit())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "https://shopgo.example.com"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "api-gateway", "version": Version})
	})
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	auth := middleware.Auth(jwtSecret)
	adminOnly := middleware.RequireRole("admin")

	// Public routes — proxy to services without auth
	r.Any("/api/v1/auth/*path", rp.Handler("user-service"))
	r.Any("/api/v1/products", rp.Handler("product-service"))
	r.Any("/api/v1/products/*path", rp.Handler("product-service"))

	// Authenticated routes
	authRoutes := r.Group("/api/v1", auth)
	{
		authRoutes.Any("/users/me", rp.Handler("user-service"))
		authRoutes.Any("/users/me/*path", rp.Handler("user-service"))

		authRoutes.Any("/orders", rp.Handler("order-service"))
		authRoutes.Any("/orders/*path", rp.Handler("order-service"))

		authRoutes.Any("/payments", rp.Handler("payment-service"))
		authRoutes.Any("/payments/*path", rp.Handler("payment-service"))

		authRoutes.Any("/inventory", rp.Handler("inventory-service"))
		authRoutes.Any("/inventory/*path", rp.Handler("inventory-service"))
	}

	// Admin-only routes
	adminRoutes := r.Group("/api/v1/admin", auth, adminOnly)
	{
		adminRoutes.Any("/users", rp.Handler("user-service"))
		adminRoutes.Any("/users/*path", rp.Handler("user-service"))
	}

	addr := fmt.Sprintf("%s:%d", viper.GetString("SERVER_HOST"), viper.GetInt("SERVER_PORT"))
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  90 * time.Second,
	}

	go func() {
		log.Info().Str("addr", addr).Msg("api-gateway listening")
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
	log.Info().Msg("api-gateway stopped")
}
