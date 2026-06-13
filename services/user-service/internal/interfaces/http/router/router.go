package router

import (
	"net/http"

	httphandler "github.com/ecommerce/user-service/internal/interfaces/http/handler"
	"github.com/ecommerce/user-service/internal/interfaces/http/middleware"
	jwtpkg "github.com/ecommerce/user-service/pkg/jwt"
	"github.com/ecommerce/user-service/pkg/metrics"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Setup(
	userHandler *httphandler.UserHandler,
	jwtManager *jwtpkg.Manager,
	m *metrics.Metrics,
) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.Metrics(m))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "user-service"})
	})
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		users := v1.Group("/users")
		users.Use(middleware.Auth(jwtManager))
		{
			users.GET("/me", userHandler.GetProfile)
			users.GET("/:id", middleware.RequireRole("admin"), userHandler.GetUser)
			users.GET("", middleware.RequireRole("admin"), userHandler.ListUsers)
		}
	}

	return r
}
