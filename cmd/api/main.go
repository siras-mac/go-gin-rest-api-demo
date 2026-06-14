package main

import (
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"

	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/config"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/handler"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/pkg/cache"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/pkg/database"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/pkg/jwt"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/pkg/logger"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/repository"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/usecase"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/migrations"
)

func main() {
	logger.Init()
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("database connection failed")
	}
	defer db.Close()

	if err := database.RunMigrations(db, migrations.Files); err != nil {
		log.Fatal().Err(err).Msg("migrations failed")
	}
	seedAdmin(db)

	redisCache := cache.NewRedis(cfg.RedisAddr, cfg.RedisPassword)
	jwtManager := jwt.NewManager(cfg.JWTSecret, cfg.JWTExpiryMinutes)

	productRepo := repository.NewProductRepository(db)
	userRepo := repository.NewUserRepository(db)

	productUC := usecase.NewProductUsecase(productRepo, redisCache)
	authUC := usecase.NewAuthUsecase(userRepo, jwtManager)

	router := handler.NewRouter(
		handler.NewAuthHandler(authUC),
		handler.NewProductHandler(productUC),
		handler.NewHealthHandler(db),
		jwtManager,
	)

	log.Info().Str("port", cfg.AppPort).Msg("server starting")
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal().Err(err).Msg("server stopped")
	}
}

// seedAdmin inserts a demo admin login the first time the app starts.
func seedAdmin(db *sqlx.DB) {
	var count int
	if err := db.Get(&count, "SELECT count(*) FROM users"); err != nil {
		log.Warn().Err(err).Msg("seed check failed")
		return
	}
	if count > 0 {
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("Admin@123"), bcrypt.DefaultCost)
	if _, err := db.Exec(
		`INSERT INTO users (email, full_name, password_hash, role) VALUES ($1, $2, $3, $4)`,
		"admin@demo.local", "Admin User", string(hash), "admin",
	); err != nil {
		log.Warn().Err(err).Msg("seed admin failed")
		return
	}
	log.Info().Msg("seeded admin user (admin@demo.local / Admin@123)")
}
