package repository

import (
	"mampu-digital-wallet/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WalletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) FindByUserID(userID uint) (*model.Wallet, error) {
	var wallet model.Wallet
	if err := r.db.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *WalletRepository) FindByUserIDForUpdate(tx *gorm.DB, userID uint) (*model.Wallet, error) {
	var wallet model.Wallet
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *WalletRepository) Save(tx *gorm.DB, wallet *model.Wallet) error {
	return tx.Save(wallet).Error
}
