package service

import (
	"errors"
	"testing"

	"mampu-digital-wallet/internal/model"

	"gorm.io/gorm"
)

// mockRepo implements UserRepo for testing.
type mockRepo struct {
	users map[uint]*model.User
}

func (m *mockRepo) FindByID(id uint) (*model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	copy := *u
	return &copy, nil
}

func (m *mockRepo) FindByIDForUpdate(_ *gorm.DB, id uint) (*model.User, error) {
	return m.FindByID(id)
}

func (m *mockRepo) Save(_ *gorm.DB, user *model.User) error {
	m.users[user.ID] = user
	return nil
}

func newMockRepo(users ...*model.User) *mockRepo {
	m := &mockRepo{users: make(map[uint]*model.User)}
	for _, u := range users {
		m.users[u.ID] = u
	}
	return m
}

func TestGetBalance_Success(t *testing.T) {
	repo := newMockRepo(&model.User{ID: 1, Name: "Mulyono", Balance: 500_000})
	svc := &UserService{repo: repo}

	user, err := svc.GetBalance(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Balance != 500_000 {
		t.Errorf("expected balance 500000, got %d", user.Balance)
	}
}

func TestGetBalance_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := &UserService{repo: repo}

	_, err := svc.GetBalance(99)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestWithdraw_InvalidAmount(t *testing.T) {
	svc := &UserService{}

	tests := []struct {
		name   string
		amount int64
	}{
		{"zero", 0},
		{"negative", -100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Withdraw(1, tt.amount)
			if !errors.Is(err, ErrInvalidAmount) {
				t.Fatalf("expected ErrInvalidAmount, got %v", err)
			}
		})
	}
}
