package routers

import (
	"agnos/internal/handler"
	"agnos/internal/interfaces"
	"agnos/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func PatientRouter(r *gin.Engine, h *handler.PatientHandler, tokenManager interfaces.TokenManager) {
	auth := middleware.Authorize(tokenManager)

	patientRouter := r.Group("/patient")

	patientRouter.Use(auth)
	patientRouter.GET("/search/:id", h.SearchPatientByHospital)
}