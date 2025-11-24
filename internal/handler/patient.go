package handler

import (
	"agnos/internal/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PatientHandler struct {
	patientService interfaces.PatientService
}

func NewPatientHandler(patientService interfaces.PatientService) *PatientHandler {
	return &PatientHandler{
		patientService: patientService,
	}
}

func (h *PatientHandler) SearchPatientByHospital(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	hospital := ctx.GetString("hospital")

	res, err := h.patientService.SearchPatientByHospital(hospital, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, res)
}