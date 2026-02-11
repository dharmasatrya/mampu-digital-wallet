package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mampu-digital-wallet/internal/model"
	"mampu-digital-wallet/internal/service"

	"github.com/labstack/echo/v4"
)

// mockService implements UserServicer for testing.
type mockService struct {
	users map[uint]*model.User
}

func (m *mockService) GetBalance(id uint) (*model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, service.ErrUserNotFound
	}
	return u, nil
}

func (m *mockService) Withdraw(id uint, amount int64) (*model.User, error) {
	if amount <= 0 {
		return nil, service.ErrInvalidAmount
	}
	u, ok := m.users[id]
	if !ok {
		return nil, service.ErrUserNotFound
	}
	if u.Balance < amount {
		return nil, service.ErrInsufficientBalance
	}
	u.Balance -= amount
	return u, nil
}

func newMockService(users ...*model.User) *mockService {
	m := &mockService{users: make(map[uint]*model.User)}
	for _, u := range users {
		m.users[u.ID] = u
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
	svc := newMockService(&model.User{ID: 1, Name: "Mulyono", Balance: 1_000_000})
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
	svc := newMockService(&model.User{ID: 1, Name: "Mulyono", Balance: 100})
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
	svc := newMockService(&model.User{ID: 1, Name: "Mulyono", Balance: 1_000_000})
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
	if svc.users[1].Balance != 950_000 {
		t.Errorf("expected balance 950000, got %d", svc.users[1].Balance)
	}
}
