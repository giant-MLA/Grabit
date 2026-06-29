package services

import (
	"errors"

	"github.com/paymentplatform/payment-gateway-service/models"
	"github.com/paymentplatform/payment-gateway-service/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// WalletService owns wallet reads and movement primitives.
// All balance updates take a *gorm.DB (the transaction handle from caller)
// and use SELECT ... FOR UPDATE to prevent lost-update races.
type WalletService struct {
	db *gorm.DB
}

func NewWalletService(db *gorm.DB) *WalletService {
	return &WalletService{db: db}
}

// ErrWalletNotFound / ErrInsufficientFunds / ErrWalletLocked are exported for callers.
var (
	ErrWalletNotFound    = errors.New("wallet not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrWalletLocked      = errors.New("wallet is not active")
)

// getForUpdate locks the wallet row inside the supplied tx (Postgres-compatible).
func (s *WalletService) getForUpdate(tx *gorm.DB, userID string) (*models.Wallet, error) {
	var w models.Wallet
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ?", userID).
		First(&w).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}
	return &w, nil
}

// createIfMissing inserts an empty wallet if absent (still inside the caller's tx).
func (s *WalletService) createIfMissing(tx *gorm.DB, userID string) (*models.Wallet, error) {
	w := &models.Wallet{UserID: userID, Balance: "0", Reserved: "0", Status: models.WalletActive}
	if err := tx.Where("user_id = ?", userID).FirstOrCreate(w).Error; err != nil {
		return nil, err
	}
	if w.Status != models.WalletActive {
		return nil, ErrWalletLocked
	}
	return w, nil
}

// GetWallet returns the wallet without locking — for read-only endpoints.
func (s *WalletService) GetWallet(userID string) (*models.Wallet, error) {
	var w models.Wallet
	if err := s.db.Where("user_id = ?", userID).First(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewError(utils.ErrWalletNotFound, "wallet not found")
		}
		return nil, utils.NewErrorWithDetails(utils.ErrInternal, "failed to retrieve wallet", err.Error())
	}
	return &w, nil
}

// CreateWallet creates a wallet outside any transaction.
func (s *WalletService) CreateWallet(userID string) (*models.Wallet, error) {
	w := &models.Wallet{UserID: userID, Balance: "0", Reserved: "0", Status: models.WalletActive}
	if err := s.db.Create(w).Error; err != nil {
		return nil, utils.NewErrorWithDetails(utils.ErrInternal, "failed to create wallet", err.Error())
	}
	return w, nil
}

// ReserveFunds moves `amount` from balance→reserved for the buyer.
// Creates the wallet if missing.
func (s *WalletService) ReserveFunds(tx *gorm.DB, userID, amountStr string) (*models.Wallet, error) {
	w, err := s.createIfMissing(tx, userID)
	if err != nil {
		return nil, err
	}
	w, err = s.getForUpdate(tx, userID)
	if err != nil {
		return nil, err
	}
	if w.Status != models.WalletActive {
		return nil, ErrWalletLocked
	}
	ok, err := decimalGreaterEqual(w.Balance, amountStr)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrInsufficientFunds
	}
	newBal, err := decimalSub(w.Balance, amountStr)
	if err != nil {
		return nil, err
	}
	newRes, err := decimalAdd(w.Reserved, amountStr)
	if err != nil {
		return nil, err
	}
	w.Balance = newBal
	w.Reserved = newRes
	if err := tx.Save(w).Error; err != nil {
		return nil, err
	}
	return w, nil
}

// ReleaseFundsToSeller moves `amount` from buyer.reserved → 0 and credits
// seller.balance. Both wallets are row-locked.
func (s *WalletService) ReleaseFundsToSeller(tx *gorm.DB, buyerUserID, sellerUserID, amountStr string) error {
	bw, err := s.getForUpdate(tx, buyerUserID)
	if err != nil {
		return err
	}
	ok, err := decimalGreaterEqual(bw.Reserved, amountStr)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInsufficientFunds
	}
	newRes, err := decimalSub(bw.Reserved, amountStr)
	if err != nil {
		return err
	}
	bw.Reserved = newRes
	if err := tx.Save(bw).Error; err != nil {
		return err
	}

	sw, err := s.createIfMissing(tx, sellerUserID)
	if err != nil {
		return err
	}
	sw, err = s.getForUpdate(tx, sellerUserID)
	if err != nil {
		return err
	}
	newBal, err := decimalAdd(sw.Balance, amountStr)
	if err != nil {
		return err
	}
	sw.Balance = newBal
	if err := tx.Save(sw).Error; err != nil {
		return err
	}
	return nil
}

// RefundToBuyer moves `amount` from buyer.reserved → buyer.balance.
func (s *WalletService) RefundToBuyer(tx *gorm.DB, buyerUserID, amountStr string) error {
	bw, err := s.getForUpdate(tx, buyerUserID)
	if err != nil {
		return err
	}
	ok, err := decimalGreaterEqual(bw.Reserved, amountStr)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInsufficientFunds
	}
	newRes, err := decimalSub(bw.Reserved, amountStr)
	if err != nil {
		return err
	}
	newBal, err := decimalAdd(bw.Balance, amountStr)
	if err != nil {
		return err
	}
	bw.Reserved = newRes
	bw.Balance = newBal
	return tx.Save(bw).Error
}
