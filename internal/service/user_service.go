package service

import (
	"errors"

	"mampu-digital-wallet/internal/model"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

type UserRepo interface {
	FindByID(id uint) (*model.User, error)
	FindByIDForUpdate(tx *gorm.DB, id uint) (*model.User, error)
	Save(tx *gorm.DB, user *model.User) error
}

type UserService struct {
	repo UserRepo
	db   *gorm.DB
}

func NewUserService(repo UserRepo, db *gorm.DB) *UserService {
	return &UserService{repo: repo, db: db}
}

func (s *UserService) GetBalance(id uint) (*model.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) Withdraw(id uint, amount int64) (*model.User, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	var user *model.User

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		user, err = s.repo.FindByIDForUpdate(tx, id)
		if err != nil {
			return err
		}

		if user.Balance < amount {
			return ErrInsufficientBalance
		}

		user.Balance -= amount
		return s.repo.Save(tx, user)
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}
