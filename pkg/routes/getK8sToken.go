package routes

import (
	"k8s-metadata-server/pkg/kubernetesClient"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

const defaultDuration = 10 * time.Minute
const maxDuration = 1 * time.Hour


func GetK8sToken(c echo.Context) error {
	srcIp := c.Request().RemoteAddr

	k8sClient, err := kubernetesClient.NewClient()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"message": "error creating kubernetes client",
			"error":   err.Error(),
		})
	}

	podInfo, err := k8sClient.GetPodByIP(c.Request().Context(), srcIp)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"message": "error getting pod info",
			"error":   err.Error(),
		})
	}

	duration := c.QueryParam("duration")

	d, err := time.ParseDuration(duration)
	if err != nil {
		slog.Error("error parsing duration", "error", err)
		d = defaultDuration
	}

	if d > maxDuration {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"message": "duration cannot exceed 1 hour",
		})
	}

	token, err := k8sClient.GetTokenOnBehalfOfServiceAccount(c.Request().Context(), podInfo.GetNamespace(), podInfo.Spec.ServiceAccountName, d)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"token": token,
	})

}
