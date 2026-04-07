package handler

import "github.com/gin-gonic/gin"

type Handler struct {
	Env string
}

func (h *Handler) HealthcheckHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
		"env":    h.Env,
	})
}
