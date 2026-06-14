package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/middleware"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/pkg/jwt"
)

// NewRouter wires routes and middleware. Read endpoints are public; writes require a JWT.
func NewRouter(authH *AuthHandler, productH *ProductHandler, healthH *HealthHandler, jwtMgr *jwt.Manager) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.RequestLogger())

	r.GET("/health", healthH.Health)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", authH.Login)
		v1.GET("/products", productH.List)
		v1.GET("/products/:id", productH.Get)

		secured := v1.Group("")
		secured.Use(middleware.Auth(jwtMgr))
		{
			secured.POST("/products", productH.Create)
			secured.PUT("/products/:id", productH.Update)
			secured.DELETE("/products/:id", productH.Delete)
		}
	}

	return r
}
