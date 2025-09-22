package database

import (
	"time"
	
	"github.com/paymentplatform/payment-gateway-service/utils"
	"gorm.io/gorm"
)

// DBConfig holds database configuration
type DBConfig struct {
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
}

// ConfigureDB configures the database connection pool
func ConfigureDB(db *gorm.DB, config DBConfig) error {
	sqlDB, err := db.DB()
	if err != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to get database instance", err.Error())
	}
	
	// Set connection pool settings
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(config.ConnMaxLifetime)
	
	return nil
}

// PingDB checks if the database is reachable
func PingDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to get database instance", err.Error())
	}
	
	if err := sqlDB.Ping(); err != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "database is not reachable", err.Error())
	}
	
	return nil
}

// TransactionFunc represents a function that operates within a database transaction
type TransactionFunc func(tx *gorm.DB) error

// WithTransaction executes a function within a database transaction
func WithTransaction(db *gorm.DB, fn TransactionFunc) error {
	tx := db.Begin()
	if tx.Error != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to begin transaction", tx.Error.Error())
	}
	
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r) // Re-throw panic after rollback
		}
	}()
	
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	
	if err := tx.Commit().Error; err != nil {
		return utils.NewErrorWithDetails(utils.ErrInternal, "failed to commit transaction", err.Error())
	}
	
	return nil
}