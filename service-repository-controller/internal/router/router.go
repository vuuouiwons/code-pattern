package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"service-repository-controller/internal/controller"
	"service-repository-controller/internal/middleware"
	"service-repository-controller/pkg/response"
)

// Setup creates and configures the Gin engine with all public and protected routes.
func Setup(
	authCtrl controller.AuthController,
	dataCtrl controller.DataController,
	tokenValidator middleware.TokenValidator,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		response.Success(c, http.StatusOK, "OK", gin.H{"status": "healthy"})
	})

	v1 := r.Group("/api/v1")
	{
		// Public authentication routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authCtrl.Register)
			auth.POST("/login", authCtrl.Login)
		}

		// Protected Data CRUD routes
		data := v1.Group("/data")
		data.Use(middleware.JWTAuth(tokenValidator))
		{
			data.POST("", dataCtrl.BulkCreate)
			data.GET("", dataCtrl.GetAll)
			data.GET("/:id", dataCtrl.GetByID)
			data.PUT("", dataCtrl.BulkUpdate)
			data.DELETE("", dataCtrl.BulkDelete)
		}
	}

	return r
}
