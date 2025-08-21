package routes

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/yourusername/go-gin-auth-api/delivery/http/handlers"
	"github.com/yourusername/go-gin-auth-api/delivery/http/middleware"
	"github.com/yourusername/go-gin-auth-api/pkg/jwt"
)

func SetupRoutes(r *gin.Engine, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler, jwtService jwt.JWTService) {
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)
		}

		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware(jwtService))
		{
			users.GET("/profile", userHandler.GetProfile)
			users.PUT("/profile", userHandler.UpdateProfile)
			users.PUT("/change-password", userHandler.ChangePassword)
			users.POST("/logout", authHandler.Logout)

			// Admin only
			users.GET("/", middleware.AdminMiddleware(), userHandler.ListUsers)
			users.DELETE("/:id", middleware.AdminMiddleware(), userHandler.DeleteUser)
		}
	}
}
