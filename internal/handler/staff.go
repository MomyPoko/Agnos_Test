package handler

import (
	"agnos/internal/entities"
	"agnos/internal/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
)

type StaffHandler struct {
	staffService interfaces.StaffService
}

func NewStaffHandler(staffService interfaces.StaffService) *StaffHandler {
	return &StaffHandler{
		staffService: staffService,
	}
}

func (h *StaffHandler) Register(ctx *gin.Context) {
	var req entities.RegisterInput
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
			})
		return
	}

	if err := h.staffService.Register(req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
	})
}

func (h *StaffHandler) Login(ctx *gin.Context) {
	var req entities.LoginInput
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
			})
		return
	}

	res, err := h.staffService.Login(req)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"token": res,
	})
}
	