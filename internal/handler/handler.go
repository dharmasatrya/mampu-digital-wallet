package handler

import (
	"errors"
	"net/http"
	"strconv"

	"mampu-digital-wallet/internal/service"

	"github.com/labstack/echo/v4"
)

var ErrInvalidUserID = errors.New("invalid user id")

type WalletServicer interface {
	GetBalance(userID uint) (*service.BalanceResponse, error)
	Withdraw(userID uint, amount int64) (*service.BalanceResponse, error)
}

type Handler struct {
	svc WalletServicer
}

func NewHandler(svc WalletServicer) *Handler {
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

	resp, err := h.svc.GetBalance(uint(id))
	if err != nil {
		status, msg := mapServiceError(err)
		return ErrorResponse(c, status, msg)
	}

	return SuccessResponse(c, http.StatusOK, "balance retrieved successfully", resp)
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

	resp, err := h.svc.Withdraw(uint(id), req.Amount)
	if err != nil {
		status, msg := mapServiceError(err)
		return ErrorResponse(c, status, msg)
	}

	return SuccessResponse(c, http.StatusOK, "withdrawal successful", resp)
}

func mapServiceError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, service.ErrWalletNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, service.ErrInvalidAmount):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, service.ErrInsufficientBalance):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
