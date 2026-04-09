package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/response"
	"portfolio-rebalancer/internal/service"
)

type AuthController struct {
	authService service.AuthService
}

func NewAuthController(authService service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (h *AuthController) Signup(c *gin.Context) {
	var req dto.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSONError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.authService.Signup(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrUserAlreadyExists):
			response.JSONError(c, http.StatusConflict, err.Error())
		default:
			response.JSONError(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSONData(c, http.StatusCreated, resp)
}

func (h *AuthController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSONError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalidCredentials):
			response.JSONError(c, http.StatusUnauthorized, err.Error())
		default:
			response.JSONError(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSONData(c, http.StatusOK, resp)
}
