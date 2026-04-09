package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/middleware"
	"portfolio-rebalancer/internal/response"
	"portfolio-rebalancer/internal/service"
)

type PortfolioController struct {
	portfolioService service.PortfolioService
}

func NewPortfolioController(portfolioService service.PortfolioService) *PortfolioController {
	return &PortfolioController{portfolioService: portfolioService}
}

func (h *PortfolioController) CreatePortfolio(c *gin.Context) {
	var req dto.CreatePortfolioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSONError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	authUserID := c.GetString(middleware.ContextUserIDKey)
	if authUserID == "" || authUserID != req.UserID {
		response.JSONError(c, http.StatusForbidden, "cannot create portfolio for another user")
		return
	}

	resp, err := h.portfolioService.CreatePortfolio(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrUserNotFound):
			response.JSONError(c, http.StatusNotFound, err.Error())
		case errors.Is(err, errs.ErrPortfolioExists):
			response.JSONError(c, http.StatusConflict, err.Error())
		case errors.Is(err, errs.ErrInvalidAllocation):
			response.JSONError(c, http.StatusBadRequest, err.Error())
		default:
			response.JSONError(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSONData(c, http.StatusCreated, resp)
}

func (h *PortfolioController) GetPortfolioByUserID(c *gin.Context) {
	userID := c.Param("userId")
	authUserID := c.GetString(middleware.ContextUserIDKey)

	if authUserID == "" || authUserID != userID {
		response.JSONError(c, http.StatusForbidden, "cannot access another user's portfolio")
		return
	}

	resp, err := h.portfolioService.GetPortfolioByUserID(c.Request.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrPortfolioNotFound):
			response.JSONError(c, http.StatusNotFound, err.Error())
		default:
			response.JSONError(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSONData(c, http.StatusOK, resp)
}
