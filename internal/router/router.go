package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	authhandler "github.com/pravakarpaudel/RuveraAi/internal/handler/auth"
	homehandler "github.com/pravakarpaudel/RuveraAi/internal/handler/home"
	notificationhandler "github.com/pravakarpaudel/RuveraAi/internal/handler/notification"
	producthandler "github.com/pravakarpaudel/RuveraAi/internal/handler/product"
	skinanalysishandler "github.com/pravakarpaudel/RuveraAi/internal/handler/skinanalysis"
	userhandler "github.com/pravakarpaudel/RuveraAi/internal/handler/user"
	"github.com/pravakarpaudel/RuveraAi/internal/middleware"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
)

type Handlers struct {
	Auth         *authhandler.Handler
	User         *userhandler.Handler
	SkinAnalysis *skinanalysishandler.Handler
	Product      *producthandler.Handler
	Home         *homehandler.Handler
	Notification *notificationhandler.Handler
}

func Setup(r *gin.Engine, h Handlers, jwtSvc *jwtpkg.Service) {
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")

	// Auth (rate-limited, public)
	auth := api.Group("/auth")
	auth.Use(middleware.RateLimit(5, 10))
	{
		auth.POST("/login", h.Auth.Login)
		auth.POST("/signup", h.Auth.Signup)
		auth.POST("/refresh", h.Auth.Refresh)
		auth.POST("/logout", middleware.Auth(jwtSvc), h.Auth.Logout)
	}

	// All routes below require a valid JWT
	protected := api.Group("")
	protected.Use(middleware.Auth(jwtSvc))
	{
		// User profile
		protected.GET("/users/me", h.User.GetMe)

		// Skin analysis
		skinAnalysis := protected.Group("/skin-analysis")
		{
			skinAnalysis.POST("", middleware.Role("user"), h.SkinAnalysis.Submit)
			skinAnalysis.GET("/latest", h.SkinAnalysis.GetLatest)
			skinAnalysis.GET("/latest/routine", h.SkinAnalysis.GetLatestRoutine)
		}

		// Products — static routes must be registered before /:id to take priority
		products := protected.Group("/products")
		{
			products.GET("", h.Product.List)
			products.GET("/trending", h.Product.GetTrending)
			products.GET("/bestsellers", h.Product.GetBestSellers)
			products.GET("/:id", h.Product.GetByID)
		}

		// Home aggregation
		home := protected.Group("/home")
		{
			home.GET("/dermatologists", h.Home.GetDermatologists)
			home.GET("/banners", h.Home.GetBanners)
		}

		// Notifications
		protected.GET("/notifications/unread-count", h.Notification.GetUnreadCount)
	}
}
