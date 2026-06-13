package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ecommerce/user-service/config"
	apphandler "github.com/ecommerce/user-service/internal/application/handler"
	rediscache "github.com/ecommerce/user-service/internal/infrastructure/cache/redis"
	"github.com/ecommerce/user-service/internal/infrastructure/messaging/kafka"
	postgresrepo "github.com/ecommerce/user-service/internal/infrastructure/persistence/postgres"
	httphandler "github.com/ecommerce/user-service/internal/interfaces/http/handler"
	"github.com/ecommerce/user-service/internal/interfaces/http/router"
	jwtpkg "github.com/ecommerce/user-service/pkg/jwt"
	"github.com/ecommerce/user-service/pkg/logger"
	"github.com/ecommerce/user-service/pkg/metrics"
	"github.com/ecommerce/user-service/pkg/tracer"
	"github.com/jackc/pgx/v5/pgxpool"
	redis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	_ = logger.Init(logger.Config{
		Level:   cfg.Log.Level,
		Format:  cfg.Log.Format,
		Service: cfg.App.Name,
		Version: Version,
	})

	log.Info().
		Str("env", cfg.App.Env).
		Str("version", Version).
		Str("build_time", BuildTime).
		Msg("starting user-service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ─── Tracing ─────────────────────────────────────────────────────────────
	shutdownTracer, err := tracer.Init(ctx, cfg.Telemetry.ServiceName, Version, cfg.Telemetry.Endpoint)
	if err != nil {
		log.Warn().Err(err).Msg("tracing disabled — could not connect to OTEL endpoint")
	} else {
		defer func() {
			shutdownCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
			defer c()
			if err := shutdownTracer(shutdownCtx); err != nil {
				log.Error().Err(err).Msg("tracer shutdown error")
			}
		}()
	}

	// ─── Database ─────────────────────────────────────────────────────────────
	poolCfg, err := pgxpool.ParseConfig(cfg.Database.DSN())
	if err != nil {
		log.Fatal().Err(err).Msg("failed to parse database DSN")
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create database pool")
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to ping database")
	}
	log.Info().
		Str("host", cfg.Database.Host).
		Str("db", cfg.Database.DBName).
		Msg("database connected")

	// ─── Redis ────────────────────────────────────────────────────────────────
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Warn().Err(err).Msg("redis unavailable — cache disabled")
	} else {
		log.Info().Str("addr", cfg.Redis.Addr()).Msg("redis connected")
	}

	// ─── Kafka ────────────────────────────────────────────────────────────────
	kafkaProducer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer kafkaProducer.Close()

	// ─── Dependencies ─────────────────────────────────────────────────────────
	userRepo := postgresrepo.NewUserRepository(pool)
	_ = rediscache.NewUserCache(redisClient)

	jwtManager := jwtpkg.NewManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL, cfg.JWT.RefreshTokenTTL)

	createUserHandler := apphandler.NewCreateUserHandler(userRepo, kafkaProducer)
	loginHandler := apphandler.NewLoginHandler(userRepo, jwtManager)
	getUserHandler := apphandler.NewGetUserHandler(userRepo)

	userHandler := httphandler.NewUserHandler(createUserHandler, loginHandler, getUserHandler)

	m := metrics.New("user_service")
	r := router.Setup(userHandler, jwtManager, m)

	// ─── HTTP Server ──────────────────────────────────────────────────────────
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	go func() {
		log.Info().Str("addr", addr).Msg("http server listening")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("http server error")
		}
	}()

	// ─── Graceful Shutdown ────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("forced shutdown")
	}

	log.Info().Msg("server stopped")
}
