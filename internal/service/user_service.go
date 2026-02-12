package service

import (
	"errors"

	"mampu-digital-wallet/internal/model"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

type BalanceResponse struct {
	UserID  uint   `json:"user_id"`
	Name    string `json:"name"`
	Balance int64  `json:"balance"`
}

type UserRepo interface {
	FindByID(id uint) (*model.User, error)
}

type WalletRepo interface {
	FindByUserID(userID uint) (*model.Wallet, error)
	FindByUserIDForUpdate(tx *gorm.DB, userID uint) (*model.Wallet, error)
	Save(tx *gorm.DB, wallet *model.Wallet) error
}

type WalletService struct {
	userRepo   UserRepo
	walletRepo WalletRepo
	db         *gorm.DB
}

func NewWalletService(userRepo UserRepo, walletRepo WalletRepo, db *gorm.DB) *WalletService {
	return &WalletService{userRepo: userRepo, walletRepo: walletRepo, db: db}
}

func (s *WalletService) GetBalance(userID uint) (*BalanceResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	wallet, err := s.walletRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	return &BalanceResponse{
		UserID:  user.ID,
		Name:    user.Name,
		Balance: wallet.Balance,
	}, nil
}

func (s *WalletService) Withdraw(userID uint, amount int64) (*BalanceResponse, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	var wallet *model.Wallet

	err = s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		wallet, err = s.walletRepo.FindByUserIDForUpdate(tx, userID)
		if err != nil {
			return err
		}

		if wallet.Balance < amount {
			return ErrInsufficientBalance
		}

		wallet.Balance -= amount
		return s.walletRepo.Save(tx, wallet)
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	return &BalanceResponse{
		UserID:  user.ID,
		Name:    user.Name,
		Balance: wallet.Balance,
	}, nil
}
