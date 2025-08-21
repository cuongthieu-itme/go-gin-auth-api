package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-gin-auth-api/config"
	"github.com/yourusername/go-gin-auth-api/delivery/http/handlers"
	"github.com/yourusername/go-gin-auth-api/delivery/http/middleware"
	"github.com/yourusername/go-gin-auth-api/delivery/http/routes"
	"github.com/yourusername/go-gin-auth-api/infrastructure/database"
	"github.com/yourusername/go-gin-auth-api/infrastructure/repositories"
	"github.com/yourusername/go-gin-auth-api/infrastructure/services"
	"github.com/yourusername/go-gin-auth-api/pkg/jwt"
	"github.com/yourusername/go-gin-auth-api/pkg/logger"
	"github.com/yourusername/go-gin-auth-api/usecase/implementations"
	"go.uber.org/zap"
)

func StartServer(config *config.Config) {
	logger.Init()
	err := database.Connect(config)
	if err != nil {
		logger.Logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	jwtService := jwt.NewJWTService(config)
	emailService := services.NewEmailService(config)
	userRepo := repositories.NewUserRepository()
	refreshRepo := repositories.NewRefreshTokenRepository()
	resetRepo := repositories.NewPasswordResetRepository()

	userUsecase := implementations.NewUserUsecase(userRepo)
	authUsecase := implementations.NewAuthUsecase(userRepo, refreshRepo, resetRepo, emailService, jwtService)

	authHandler := handlers.NewAuthHandler(authUsecase, userUsecase) // Pass userUsecase for register
	userHandler := handlers.NewUserHandler(userUsecase)

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggingMiddleware())

	routes.SetupRoutes(r, authHandler, userHandler, jwtService)

	err = r.Run(config.AppPort)
	if err != nil {
		logger.Logger.Fatal("Failed to start server", zap.Error(err))
	}
}
