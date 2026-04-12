package router

import (
	"k8s-metadata-server/pkg/routes"

	"github.com/labstack/echo/v4"
)

func NewRouter() (*echo.Echo, error) {
	router := echo.New()

	router.GET("/", routes.HealthCheck)
	router.GET("/healthz", routes.HealthCheck)
	v1 := router.Group("/v1")
	v1.GET("/token", routes.GetK8sToken)

	return router, nil
}
