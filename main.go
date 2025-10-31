package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"library/app/httpServer/router"
	"library/config"
	"library/util/database"
)

func main() {
	//JSON logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: true}))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil {
		slog.Warn("no .env file found, using system environment")
	}

	cfg := config.Load()
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)
	db := database.New(dsn)
	slog.Info("database ready")

	// === Build Echo via router
	e := router.New(router.Deps{
		DB:          db,
		JWTSecret:   cfg.JWTSecret,
		JWTTTLHours: cfg.JWTTTL,
	})

	addr := ":" + cfg.Port
	slog.Info("server starting", "port", cfg.Port)

	if err := e.Start(addr); err != nil {

		logger.Error("server stopped", "error", err)
		log.Fatal(err)
	}
}
