package handler

import (
	"errors"
	"net/http"
	"strconv"

	"mampu-digital-wallet/internal/model"
	"mampu-digital-wallet/internal/service"

	"github.com/labstack/echo/v4"
)

var ErrInvalidUserID = errors.New("invalid user id")

type UserServicer interface {
	GetBalance(id uint) (*model.User, error)
	Withdraw(id uint, amount int64) (*model.User, error)
}

type Handler struct {
	svc UserServicer
}

func NewHandler(svc UserServicer) *Handler {
	return &Handler{svc: svc}
}

type WithdrawRequest struct {
	Amount int64 `json:"amount"`
}

func (h *Handler) GetBalance(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return ErrorResponse(c, http.StatusBadRequest, ErrInvalidUserID.Error())
	}

	user, err := h.svc.GetBalance(uint(id))
	if err != nil {
		status, msg := mapServiceError(err)
		return ErrorResponse(c, status, msg)
	}

	return SuccessResponse(c, http.StatusOK, "balance retrieved successfully", user)
}

func (h *Handler) Withdraw(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return ErrorResponse(c, http.StatusBadRequest, ErrInvalidUserID.Error())
	}

	var req WithdrawRequest
	if err := c.Bind(&req); err != nil {
		return ErrorResponse(c, http.StatusBadRequest, "invalid request body")
	}

	user, err := h.svc.Withdraw(uint(id), req.Amount)
	if err != nil {
		status, msg := mapServiceError(err)
		return ErrorResponse(c, status, msg)
	}

	return SuccessResponse(c, http.StatusOK, "withdrawal successful", user)
}

func mapServiceError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, service.ErrInvalidAmount):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, service.ErrInsufficientBalance):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
