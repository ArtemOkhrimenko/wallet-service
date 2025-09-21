package main

import (
	"fmt"
	"log"

	"wallet-service/internal/config"
	"wallet-service/internal/handler"
	"wallet-service/internal/repository"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func main() {
	// Загрузка конфигурации
	cfg, err := config.LoadConfig("config.env")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Подключение к базе данных
	db, err := сonnectPostgres(cfg)
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}
	defer db.Close()

	// Инициализация репозитория, сервиса и обработчика
	walletTx := repository.New(db)
	walletRepo := repository.NewWalletRepositoryPostgres(db)
	walletService := service.NewWalletService(walletRepo, walletTx)
	walletHandler := handler.NewWalletHandler(walletService)

	// Настройка роутера
	router := gin.Default()

	api := router.Group("/api/v1")
	{
		api.POST("/wallet", walletHandler.HandleWalletOperation)
		api.GET("/wallets/:walletId", walletHandler.GetWalletBalance)
	}

	// Запуск сервера
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Cannot start server:", err)
	}
}

func сonnectPostgres(cfg *config.Config) (*sqlx.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Настройка пула соединений
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
