package routers

import (
	"agnos/internal/handler"

	"github.com/gin-gonic/gin"
)

func StaffRouter(r *gin.Engine, h *handler.StaffHandler) {
	staffRouter := r.Group("/staff")

	staffRouter.POST("/register", h.Register)
	staffRouter.POST("/login", h.Login)
}