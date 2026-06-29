package services

import (
	"testing"

	"github.com/paymentplatform/payment-gateway-service/models"
	"github.com/shopspring/decimal"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newTestDB opens an in-memory SQLite database.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.Wallet{}, &models.Transaction{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func mustDecimal(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.NewFromString(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func balance(t *testing.T, db *gorm.DB, userID string) decimal.Decimal {
	t.Helper()
	var w models.Wallet
	if err := db.Where("user_id = ?", userID).First(&w).Error; err != nil {
		t.Fatal(err)
	}
	return mustDecimal(t, w.Balance)
}

func reserved(t *testing.T, db *gorm.DB, userID string) decimal.Decimal {
	t.Helper()
	var w models.Wallet
	if err := db.Where("user_id = ?", userID).First(&w).Error; err != nil {
		t.Fatal(err)
	}
	return mustDecimal(t, w.Reserved)
}

func TestReserveReleaseFunds(t *testing.T) {
	db := newTestDB(t)
	ws := NewWalletService(db)

	if err := db.Create(&models.Wallet{UserID: "buyer", Balance: "100", Reserved: "0", Status: models.WalletActive}).Error; err != nil {
		t.Fatal(err)
	}

	tx := db.Begin()
	if _, err := ws.ReserveFunds(tx, "buyer", "25"); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatal(err)
	}

	if !balance(t, db, "buyer").Equal(mustDecimal(t, "75")) {
		t.Fatalf("buyer balance: %s", balance(t, db, "buyer"))
	}
	if !reserved(t, db, "buyer").Equal(mustDecimal(t, "25")) {
		t.Fatalf("buyer reserved: %s", reserved(t, db, "buyer"))
	}

	// Release to seller
	if err := db.Create(&models.Wallet{UserID: "seller", Balance: "0", Reserved: "0", Status: models.WalletActive}).Error; err != nil {
		t.Fatal(err)
	}
	tx = db.Begin()
	if err := ws.ReleaseFundsToSeller(tx, "buyer", "seller", "25"); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatal(err)
	}

	if !reserved(t, db, "buyer").Equal(mustDecimal(t, "0")) {
		t.Fatalf("buyer reserved after release: %s", reserved(t, db, "buyer"))
	}
	if !balance(t, db, "seller").Equal(mustDecimal(t, "25")) {
		t.Fatalf("seller balance: %s", balance(t, db, "seller"))
	}
}

func TestRefundToBuyer(t *testing.T) {
	db := newTestDB(t)
	ws := NewWalletService(db)

	db.Create(&models.Wallet{UserID: "buyer", Balance: "75", Reserved: "25", Status: models.WalletActive})

	tx := db.Begin()
	if err := ws.RefundToBuyer(tx, "buyer", "25"); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	tx.Commit()

	if !balance(t, db, "buyer").Equal(mustDecimal(t, "100")) {
		t.Fatalf("refund balance: %s", balance(t, db, "buyer"))
	}
	if !reserved(t, db, "buyer").Equal(mustDecimal(t, "0")) {
		t.Fatalf("refund reserved: %s", reserved(t, db, "buyer"))
	}
}

func TestInsufficientFundsRejected(t *testing.T) {
	db := newTestDB(t)
	ws := NewWalletService(db)

	db.Create(&models.Wallet{UserID: "buyer", Balance: "10", Reserved: "0", Status: models.WalletActive})

	tx := db.Begin()
	_, err := ws.ReserveFunds(tx, "buyer", "25")
	tx.Rollback()
	if err != ErrInsufficientFunds {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
}
