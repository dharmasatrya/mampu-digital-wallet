package service

import (
	"errors"
	"testing"

	"mampu-digital-wallet/internal/model"

	"gorm.io/gorm"
)

// mockUserRepo implements UserRepo for testing.
type mockUserRepo struct {
	users map[uint]*model.User
}

func (m *mockUserRepo) FindByID(id uint) (*model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	copy := *u
	return &copy, nil
}

// mockWalletRepo implements WalletRepo for testing.
type mockWalletRepo struct {
	wallets map[uint]*model.Wallet
}

func (m *mockWalletRepo) FindByUserID(userID uint) (*model.Wallet, error) {
	w, ok := m.wallets[userID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	copy := *w
	return &copy, nil
}

func (m *mockWalletRepo) FindByUserIDForUpdate(_ *gorm.DB, userID uint) (*model.Wallet, error) {
	return m.FindByUserID(userID)
}

func (m *mockWalletRepo) Save(_ *gorm.DB, wallet *model.Wallet) error {
	m.wallets[wallet.UserID] = wallet
	return nil
}

func newMockUserRepo(users ...*model.User) *mockUserRepo {
	m := &mockUserRepo{users: make(map[uint]*model.User)}
	for _, u := range users {
		m.users[u.ID] = u
	}
	return m
}

func newMockWalletRepo(wallets ...*model.Wallet) *mockWalletRepo {
	m := &mockWalletRepo{wallets: make(map[uint]*model.Wallet)}
	for _, w := range wallets {
		m.wallets[w.UserID] = w
	}
	return m
}

func TestGetBalance_Success(t *testing.T) {
	userRepo := newMockUserRepo(&model.User{ID: 1, Name: "Mulyono"})
	walletRepo := newMockWalletRepo(&model.Wallet{ID: 1, UserID: 1, Balance: 500_000})
	svc := &WalletService{userRepo: userRepo, walletRepo: walletRepo}

	resp, err := svc.GetBalance(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Balance != 500_000 {
		t.Errorf("expected balance 500000, got %d", resp.Balance)
	}
	if resp.Name != "Mulyono" {
		t.Errorf("expected name Mulyono, got %s", resp.Name)
	}
}

func TestGetBalance_NotFound(t *testing.T) {
	userRepo := newMockUserRepo()
	walletRepo := newMockWalletRepo()
	svc := &WalletService{userRepo: userRepo, walletRepo: walletRepo}

	_, err := svc.GetBalance(99)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestWithdraw_InvalidAmount(t *testing.T) {
	svc := &WalletService{}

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
