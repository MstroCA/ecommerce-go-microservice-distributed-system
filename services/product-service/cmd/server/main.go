package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ecommerce/product-service/config"
	apphandler "github.com/ecommerce/product-service/internal/application/handler"
	kafkamsg "github.com/ecommerce/product-service/internal/infrastructure/messaging/kafka"
	postgresrepo "github.com/ecommerce/product-service/internal/infrastructure/persistence/postgres"
	httphandler "github.com/ecommerce/product-service/internal/interfaces/http/handler"
	"github.com/ecommerce/product-service/internal/interfaces/http/router"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var Version = "dev"

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	level, _ := zerolog.ParseLevel(cfg.Log.Level)
	zerolog.SetGlobalLevel(level)
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().
		Str("service", "product-service").Str("version", Version).Logger()

	log.Info().Str("env", cfg.App.Env).Msg("starting product-service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	poolCfg, err := pgxpool.ParseConfig(cfg.Database.DSN())
	if err != nil {
		log.Fatal().Err(err).Msg("db config error")
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatal().Err(err).Msg("db pool error")
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("db ping failed")
	}
	log.Info().Str("db", cfg.Database.DBName).Msg("database connected")

	kafkaProducer := kafkamsg.NewProducer(cfg.Kafka.Brokers)
	defer kafkaProducer.Close()

	productRepo := postgresrepo.NewProductRepository(pool)

	cmdHandler := apphandler.NewProductCommandHandler(productRepo, kafkaProducer)
	queryHandler := apphandler.NewProductQueryHandler(productRepo)
	productHandler := httphandler.NewProductHandler(cmdHandler, queryHandler)

	r := router.Setup(productHandler)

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

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Info().Msg("stopped")
}
