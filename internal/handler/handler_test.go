package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mampu-digital-wallet/internal/service"

	"github.com/labstack/echo/v4"
)

// mockService implements WalletServicer for testing.
type mockService struct {
	balances map[uint]*service.BalanceResponse
}

func (m *mockService) GetBalance(userID uint) (*service.BalanceResponse, error) {
	b, ok := m.balances[userID]
	if !ok {
		return nil, service.ErrUserNotFound
	}
	return b, nil
}

func (m *mockService) Withdraw(userID uint, amount int64) (*service.BalanceResponse, error) {
	if amount <= 0 {
		return nil, service.ErrInvalidAmount
	}
	b, ok := m.balances[userID]
	if !ok {
		return nil, service.ErrUserNotFound
	}
	if b.Balance < amount {
		return nil, service.ErrInsufficientBalance
	}
	b.Balance -= amount
	return b, nil
}

func newMockService(entries ...*service.BalanceResponse) *mockService {
	m := &mockService{balances: make(map[uint]*service.BalanceResponse)}
	for _, e := range entries {
		m.balances[e.UserID] = e
	}
	return m
}

func TestGetBalance_InvalidID(t *testing.T) {
	h := NewHandler(newMockService())
	e := echo.New()

	tests := []struct {
		name string
		id   string
	}{
		{"non-numeric", "abc"},
		{"zero", "0"},
		{"negative", "-1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetPath("/api/v1/users/:id/balance")
			c.SetParamNames("id")
			c.SetParamValues(tt.id)

			_ = h.GetBalance(c)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d", rec.Code)
			}
		})
	}
}

func TestGetBalance_NotFound(t *testing.T) {
	h := NewHandler(newMockService())
	e := echo.New()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/users/:id/balance")
	c.SetParamNames("id")
	c.SetParamValues("99")

	_ = h.GetBalance(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestGetBalance_Success(t *testing.T) {
	svc := newMockService(&service.BalanceResponse{UserID: 1, Name: "Mulyono", Balance: 1_000_000})
	h := NewHandler(svc)
	e := echo.New()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/users/:id/balance")
	c.SetParamNames("id")
	c.SetParamValues("1")

	_ = h.GetBalance(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if !resp.Success {
		t.Error("expected success true")
	}
}

func TestWithdraw_InvalidID(t *testing.T) {
	h := NewHandler(newMockService())
	e := echo.New()

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"amount":100}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/users/:id/withdraw")
	c.SetParamNames("id")
	c.SetParamValues("abc")

	_ = h.Withdraw(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestWithdraw_InsufficientBalance(t *testing.T) {
	svc := newMockService(&service.BalanceResponse{UserID: 1, Name: "Mulyono", Balance: 100})
	h := NewHandler(svc)
	e := echo.New()

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"amount":500}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/users/:id/withdraw")
	c.SetParamNames("id")
	c.SetParamValues("1")

	_ = h.Withdraw(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestWithdraw_Success(t *testing.T) {
	svc := newMockService(&service.BalanceResponse{UserID: 1, Name: "Mulyono", Balance: 1_000_000})
	h := NewHandler(svc)
	e := echo.New()

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"amount":50000}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/users/:id/withdraw")
	c.SetParamNames("id")
	c.SetParamValues("1")

	_ = h.Withdraw(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if !resp.Success {
		t.Error("expected success true")
	}

	// Verify balance deducted in mock
	if svc.balances[1].Balance != 950_000 {
		t.Errorf("expected balance 950000, got %d", svc.balances[1].Balance)
	}
}
