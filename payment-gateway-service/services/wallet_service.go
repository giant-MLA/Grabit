package services

import (
	"github.com/paymentplatform/payment-gateway-service/models"
	"github.com/paymentplatform/payment-gateway-service/utils"
	"github.com/paymentplatform/payment-gateway-service/utils/validation"
	"gorm.io/gorm"
)

type WalletService struct {
	db *gorm.DB
}

func NewWalletService(db *gorm.DB) *WalletService {
	return &WalletService{db: db}
}

func (s *WalletService) ReserveFunds(userID string, amount float64) error {
	// Validate inputs
	if err := validation.ValidateUserID(userID); err != nil {
		return err
	}
	
	if err := validation.ValidateAmount(amount); err != nil {
		return err
	}

	var wallet models.Wallet
	if err := s.db.Where("user_id = ?", userID).FirstOrCreate(&wallet).Error; err != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to retrieve wallet", err.Error())
	}

	// Check if wallet is active
	if wallet.Status != models.WalletActive {
		return utils.NewError(utils.ErrForbidden, "wallet is not active")
	}

	// Check if sufficient funds are available
	if wallet.Balance < amount {
		return utils.NewError(utils.ErrInsufficientFunds, "insufficient funds in wallet")
	}

	wallet.Balance -= amount
	wallet.Reserved += amount
	if err := s.db.Save(&wallet).Error; err != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to reserve funds", err.Error())
	}

	return nil
}

func (s *WalletService) ReleaseFunds(userID string, amount float64) error {
	// Validate inputs
	if err := validation.ValidateUserID(userID); err != nil {
		return err
	}
	
	if err := validation.ValidateAmount(amount); err != nil {
		return err
	}

	var wallet models.Wallet
	if err := s.db.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.NewError(utils.ErrWalletNotFound, "wallet not found")
		}
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to retrieve wallet", err.Error())
	}

	// Check if sufficient reserved funds are available
	if wallet.Reserved < amount {
		return utils.NewError(utils.ErrInsufficientFunds, "insufficient reserved funds")
	}

	wallet.Reserved -= amount
	if err := s.db.Save(&wallet).Error; err != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to release funds", err.Error())
	}

	return nil
}

// GetWallet retrieves a wallet by user ID
func (s *WalletService) GetWallet(userID string) (*models.Wallet, error) {
	// Validate input
	if err := validation.ValidateUserID(userID); err != nil {
		return nil, err
	}

	var wallet models.Wallet
	if err := s.db.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, utils.NewError(utils.ErrWalletNotFound, "wallet not found")
		}
		return nil, utils.NewErrorWithDetails(utils.ErrInternal, "failed to retrieve wallet", err.Error())
	}
	return &wallet, nil
}

// CreateWallet creates a new wallet for a user
func (s *WalletService) CreateWallet(userID string) (*models.Wallet, error) {
	// Validate input
	if err := validation.ValidateUserID(userID); err != nil {
		return nil, err
	}

	wallet := models.Wallet{
		UserID: userID,
		Status: models.WalletActive,
	}
	
	if err := s.db.Create(&wallet).Error; err != nil {
		return nil, utils.NewErrorWithDetails(utils.ErrInternal, "failed to create wallet", err.Error())
	}
	
	return &wallet, nil
}