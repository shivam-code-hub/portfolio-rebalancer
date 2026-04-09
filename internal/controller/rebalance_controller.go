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

type RebalanceController struct {
	rebalanceService service.RebalanceService
}

func NewRebalanceController(rebalanceService service.RebalanceService) *RebalanceController {
	return &RebalanceController{rebalanceService: rebalanceService}
}

func (h *RebalanceController) Rebalance(c *gin.Context) {
	var req dto.RebalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSONError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	authUserID := c.GetString(middleware.ContextUserIDKey)
	if authUserID == "" || authUserID != req.UserID {
		response.JSONError(c, http.StatusForbidden, "cannot rebalance another user's portfolio")
		return
	}

	resp, err := h.rebalanceService.Rebalance(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrPortfolioNotFound):
			response.JSONError(c, http.StatusNotFound, err.Error())
		case errors.Is(err, errs.ErrInvalidAllocation):
			response.JSONError(c, http.StatusBadRequest, err.Error())
		default:
			response.JSONError(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSONData(c, http.StatusOK, gin.H{
		"transactions": resp,
	})
}

func (h *RebalanceController) CreateAsyncJob(c *gin.Context) {
	var req dto.RebalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSONError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	authUserID := c.GetString(middleware.ContextUserIDKey)
	if authUserID == "" || authUserID != req.UserID {
		response.JSONError(c, http.StatusForbidden, "cannot rebalance another user's portfolio")
		return
	}

	resp, err := h.rebalanceService.CreateAsyncJob(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrPortfolioNotFound):
			response.JSONError(c, http.StatusNotFound, err.Error())
		case errors.Is(err, errs.ErrInvalidAllocation):
			response.JSONError(c, http.StatusBadRequest, err.Error())
		default:
			response.JSONError(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSONData(c, http.StatusAccepted, resp)
}

func (h *RebalanceController) GetTransactionsByUserID(c *gin.Context) {
	userID := c.Param("userId")
	authUserID := c.GetString(middleware.ContextUserIDKey)

	if authUserID == "" || authUserID != userID {
		response.JSONError(c, http.StatusForbidden, "cannot access another user's transactions")
		return
	}

	resp, err := h.rebalanceService.GetTransactionsByUserID(c.Request.Context(), userID)
	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSONData(c, http.StatusOK, gin.H{
		"transactions": resp,
	})
}

func (h *RebalanceController) GetJobByRequestID(c *gin.Context) {
	authUserID := c.GetString(middleware.ContextUserIDKey)
	if authUserID == "" {
		response.JSONError(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	requestID := c.Param("requestId")

	resp, err := h.rebalanceService.GetJobByRequestIDForUser(
		c.Request.Context(),
		authUserID,
		requestID,
	)
	if err != nil {
		if errors.Is(err, errs.ErrRebalanceJobNotFound) {
			response.JSONError(c, http.StatusNotFound, "job not found")
			return
		}
		response.JSONError(c, http.StatusInternalServerError, "internal error")
		return
	}

	response.JSONData(c, http.StatusOK, resp)
}
