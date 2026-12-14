package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"clean-code/internal/adapter/http/handler"
	"clean-code/internal/adapter/http/middleware"
	"clean-code/internal/adapter/http/response"
	"clean-code/internal/domain"
)

// NewEngine configures the Gin engine, middleware, and all v1 API routes.
func NewEngine(
	ginMode string,
	authHandler *handler.AuthHandler,
	dataHandler *handler.DataHandler,
	tokenProvider domain.TokenProvider,
) *gin.Engine {
	gin.SetMode(ginMode)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		// Public authentication routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected Data CRUD routes
		data := v1.Group("/data")
		data.Use(middleware.JWTAuth(tokenProvider))
		{
			data.POST("", dataHandler.BulkCreate)
			data.GET("", dataHandler.GetAll)
			data.GET("/:id", dataHandler.GetByID)
			data.PUT("", dataHandler.BulkUpdate)
			data.DELETE("", dataHandler.BulkDelete)
		}
	}

	return r
}
