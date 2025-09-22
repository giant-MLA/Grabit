package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/paymentplatform/payment-gateway-service/models"
	"github.com/paymentplatform/payment-gateway-service/utils"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
)

type TransactionError struct {
	Code    string
	Message string
}

func (e *TransactionError) Error() string {
	return e.Message
}

const (
	ErrInsufficientFunds   = "INSUFFICIENT_FUNDS"
	ErrTransactionNotFound = "TRANSACTION_NOT_FOUND"
	ErrInvalidStatus       = "INVALID_STATUS"
)

type KafkaProducer interface {
	Publish(topic, message string) error
	Close() error
}

type KafkaProducerImpl struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string, topic string) (*KafkaProducerImpl, error) {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.Hash{},
	}

	return &KafkaProducerImpl{writer: w}, nil
}

func (k *KafkaProducerImpl) Publish(topic, message string) error {
	return k.writer.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte(topic),
			Value: []byte(message),
		},
	)
}

func (k *KafkaProducerImpl) Close() error {
	return k.writer.Close()
}

type TransactionService struct {
	db           *gorm.DB
	walletService *WalletService
	kafkaProducer KafkaProducer
}

func NewTransactionService(db *gorm.DB, walletService *WalletService, kafkaProducer KafkaProducer) *TransactionService {
	return &TransactionService{db: db, walletService: walletService, kafkaProducer: kafkaProducer}
}

func (s *TransactionService) ReservePayment(userID string, amount, fee, orderID float64) error {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := s.walletService.ReserveFunds(userID, amount+fee); err != nil {
		tx.Rollback()
		if errors.Is(err, errors.New("insufficient funds")) {
			return &TransactionError{Code: ErrInsufficientFunds, Message: err.Error()}
		}
		return err
	}

	transaction := models.Transaction{
		OrderID:        fmt.Sprintf("%f", orderID),
		UserID:         userID,
		Amount:         amount,
		TransactionFee: fee,
		TotalAmount:    amount + fee,
		Status:         "RESERVED",
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := s.kafkaProducer.Publish("payment-events", fmt.Sprintf(`{"orderId": "%s", "status": "RESERVED"}`, orderID)); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *TransactionService) ReleaseFunds(orderID string) error {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var transaction models.Transaction
	if err := tx.Where("order_id = ? AND status = ?", orderID, "RESERVED").First(&transaction).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &TransactionError{Code: ErrTransactionNotFound, Message: "transaction not found or not in reserved state"}
		}
		return err
	}

	if err := s.walletService.ReleaseFunds(transaction.UserID, transaction.TotalAmount); err != nil {
		tx.Rollback()
		return err
	}

	transaction.Status = "COMPLETED"
	if err := tx.Save(&transaction).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := s.kafkaProducer.Publish("payment-events", fmt.Sprintf(`{"orderId": "%s", "status": "COMPLETED"}`, orderID)); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *TransactionService) GetTransaction(orderID string) (*models.Transaction, error) {
	var transaction models.Transaction
	if err := s.db.Where("order_id = ?", orderID).First(&transaction).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &TransactionError{Code: ErrTransactionNotFound, Message: "transaction not found"}
		}
		return nil, utils.NewErrorWithDetails(utils.ErrInternal, "failed to retrieve transaction", err.Error())
	}
	
	return &transaction, nil
}

func (s *TransactionService) CancelTransaction(orderID string) error {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var transaction models.Transaction
	if err := tx.Where("order_id = ? AND status = ?", orderID, "RESERVED").First(&transaction).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &TransactionError{Code: ErrTransactionNotFound, Message: "transaction not found or not in reserved state"}
		}
		return err
	}

	if err := s.walletService.ReleaseFunds(transaction.UserID, transaction.TotalAmount); err != nil {
		tx.Rollback()
		return err
	}

	transaction.Status = "CANCELLED"
	if err := tx.Save(&transaction).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := s.kafkaProducer.Publish("payment-events", fmt.Sprintf(`{"orderId": "%s", "status": "CANCELLED"}`, orderID)); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}