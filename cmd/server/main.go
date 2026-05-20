package main

import (
	"context"
	"log"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/pravakarpaudel/RuveraAi/internal/config"
	authhandler "github.com/pravakarpaudel/RuveraAi/internal/handler/auth"
	homehandler "github.com/pravakarpaudel/RuveraAi/internal/handler/home"
	notificationhandler "github.com/pravakarpaudel/RuveraAi/internal/handler/notification"
	producthandler "github.com/pravakarpaudel/RuveraAi/internal/handler/product"
	skinanalysishandler "github.com/pravakarpaudel/RuveraAi/internal/handler/skinanalysis"
	userhandler "github.com/pravakarpaudel/RuveraAi/internal/handler/user"
	"github.com/pravakarpaudel/RuveraAi/internal/repository"
	"github.com/pravakarpaudel/RuveraAi/internal/repository/postgres"
	"github.com/pravakarpaudel/RuveraAi/internal/router"
	"github.com/pravakarpaudel/RuveraAi/internal/service"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	ctx := context.Background()
	db, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	jwtSvc := jwtpkg.New(cfg.JWTSecret, cfg.JWTAccessTTL)

	// Repositories
	userRepo := postgres.NewUserRepo(db)
	refreshTokenRepo := postgres.NewRefreshTokenRepo(db)
	skinAnalysisRepo := postgres.NewSkinAnalysisRepo(db)
	productRepo := postgres.NewProductRepo(db)
	dermRepo := postgres.NewDermatologistRepo(db)
	notificationRepo := postgres.NewNotificationRepo(db)
	bannerRepo := postgres.NewBannerRepo(db)

	// Services
	authSvc := service.NewAuthService(userRepo, refreshTokenRepo, jwtSvc, cfg.RefreshTokenTTL)
	userSvc := service.NewUserService(userRepo)
	skinAnalysisSvc := service.NewSkinAnalysisService(skinAnalysisRepo, productRepo)
	productSvc := service.NewProductService(productRepo)
	dermSvc := service.NewDermatologistService(dermRepo)
	notificationSvc := service.NewNotificationService(notificationRepo)
	bannerSvc := service.NewBannerService(bannerRepo)

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	router.Setup(r, router.Handlers{
		Auth:         authhandler.New(authSvc),
		User:         userhandler.New(userSvc),
		SkinAnalysis: skinanalysishandler.New(skinAnalysisSvc),
		Product:      producthandler.New(productSvc, skinAnalysisSvc),
		Home:         homehandler.New(dermSvc, bannerSvc),
		Notification: notificationhandler.New(notificationSvc),
	}, jwtSvc)

	slog.Info("server starting", "port", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
