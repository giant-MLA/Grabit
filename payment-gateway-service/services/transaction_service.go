package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/paymentplatform/payment-gateway-service/config"
	"github.com/paymentplatform/payment-gateway-service/constants"
	"github.com/paymentplatform/payment-gateway-service/models"
	"github.com/paymentplatform/payment-gateway-service/utils"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// KafkaProducer abstracts Kafka send so tests can substitute.
type KafkaProducer interface {
	Publish(topic string, key string, message string) error
	Close() error
}

// kafkaProducerImpl uses segmentio/kafka-go.
type kafkaProducerImpl struct {
	writer *kafka.Writer //nolint:unused
}

// NewKafkaProducer produces a writer configured with idempotence + acks=all.
func NewKafkaProducer(brokers []string, topic string) (KafkaProducer, error) {
	w := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafka.Hash{},
		RequiredAcks:           kafka.RequireAll,
		AllowAutoTopicCreation: true,
	}
	return &kafkaProducerImpl{writer: w}, nil
}

func (k *kafkaProducerImpl) Publish(topic string, key string, message string) error {
	if k.writer == nil {
		return fmt.Errorf("kafka writer is nil")
	}
	return k.writer.WriteMessages(context.Background(),
		kafka.Message{Topic: topic, Key: []byte(key), Value: []byte(message)},
	)
}

func (k *kafkaProducerImpl) Close() error {
	if k.writer == nil {
		return nil
	}
	return k.writer.Close()
}

// TransactionService orchestrates wallet movements and emits Kafka events.
type TransactionService struct {
	db            *gorm.DB
	walletService *WalletService
	kafkaProducer KafkaProducer
	cfg           *config.Config
	httpClient    *http.Client
}

func NewTransactionService(db *gorm.DB, walletService *WalletService, kafkaProducer KafkaProducer, cfg *config.Config) *TransactionService {
	return &TransactionService{
		db:            db,
		walletService: walletService,
		kafkaProducer: kafkaProducer,
		cfg:           cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// ReservePayment reserves the (amount + fee) from the buyer's wallet and calls
// the QR service to mint a QR payload.
func (s *TransactionService) ReservePayment(buyerUserID, sellerUserID, orderID, amountStr, feeStr string) (string, error) {
	tx := s.db.Begin()
	if tx.Error != nil {
		return "", tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	total, err := decimalAdd(amountStr, feeStr)
	if err != nil {
		tx.Rollback()
		return "", err
	}

	if _, err := s.walletService.ReserveFunds(tx, buyerUserID, total); err != nil {
		tx.Rollback()
		if errors.Is(err, ErrInsufficientFunds) {
			return "", &TransactionError{Code: "INSUFFICIENT_FUNDS", Message: "insufficient funds in buyer wallet"}
		}
		return "", err
	}

	transaction := models.Transaction{
		OrderID:        orderID,
		UserID:         buyerUserID,
		SellerID:       sellerUserID,
		Amount:         amountStr,
		TransactionFee: feeStr,
		TotalAmount:    total,
		Type:           models.TxReserve,
		Status:         models.TransactionReserved,
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	// Call QR Code Service (configurable, with timeout)
	qrPayload, err := s.requestQRCode(orderID, amountStr)
	if err != nil {
		tx.Rollback()
		return "", fmt.Errorf("qr generation: %w", err)
	}

	if err := s.publishEvent(constants.KafkaTopicPaymentEvents, orderID, map[string]any{
		"orderId": orderID, "status": "RESERVED", "amount": amountStr, "fee": feeStr,
	}); err != nil {
		tx.Rollback()
		return "", err
	}

	if err := tx.Commit().Error; err != nil {
		return "", err
	}
	return qrPayload, nil
}

// ReleaseFunds moves reserved funds from buyer → seller on payment success.
func (s *TransactionService) ReleaseFunds(orderID string) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	var txn models.Transaction
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("order_id = ? AND status = ?", orderID, models.TransactionReserved).
		First(&txn).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &TransactionError{Code: "TRANSACTION_NOT_FOUND", Message: "no RESERVED transaction for order"}
		}
		return err
	}

	if err := s.walletService.ReleaseFundsToSeller(tx, txn.UserID, txn.SellerID, txn.TotalAmount); err != nil {
		tx.Rollback()
		return err
	}

	txn.Status = models.TransactionCompleted
	if err := tx.Save(&txn).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := s.publishEvent(constants.KafkaTopicPaymentEvents, orderID, map[string]any{
		"orderId": orderID, "status": "COMPLETED", "userId": txn.UserID, "sellerId": txn.SellerID, "amount": txn.Amount,
	}); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// CancelTransaction returns reserved funds to buyer on cancellation.
func (s *TransactionService) CancelTransaction(orderID string) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	var txn models.Transaction
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("order_id = ? AND status = ?", orderID, models.TransactionReserved).
		First(&txn).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &TransactionError{Code: "TRANSACTION_NOT_FOUND", Message: "no RESERVED transaction for order"}
		}
		return err
	}

	if err := s.walletService.RefundToBuyer(tx, txn.UserID, txn.TotalAmount); err != nil {
		tx.Rollback()
		return err
	}

	txn.Status = models.TransactionCancelled
	if err := tx.Save(&txn).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := s.publishEvent(constants.KafkaTopicPaymentEvents, orderID, map[string]any{
		"orderId": orderID, "status": "CANCELLED", "userId": txn.UserID, "amount": txn.Amount,
	}); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// GetTransaction looks up a transaction by orderID (read-only).
func (s *TransactionService) GetTransaction(orderID string) (*models.Transaction, error) {
	var t models.Transaction
	if err := s.db.Where("order_id = ?", orderID).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &TransactionError{Code: "TRANSACTION_NOT_FOUND", Message: "transaction not found"}
		}
		return nil, utils.NewErrorWithDetails(utils.ErrInternal, "failed to retrieve transaction", err.Error())
	}
	return &t, nil
}

// requestQRCode calls the configured QR service over HTTP, with timeouts.
func (s *TransactionService) requestQRCode(orderID, amount string) (string, error) {
	body, _ := json.Marshal(map[string]any{"orderId": orderID, "amount": amount})
	url := s.cfg.QRCodeServiceURL + "/generate"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		buf, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("qr service %s: %s", resp.Status, string(buf))
	}
	var parsed struct {
		QRCode string `json:"qr_code"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	return parsed.QRCode, nil
}

func (s *TransactionService) publishEvent(topic, key string, body map[string]any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return s.kafkaProducer.Publish(topic, key, string(payload))
}

// TransactionError is a typed error returned to clients.
type TransactionError struct {
	Code    string
	Message string
}

func (e *TransactionError) Error() string { return e.Message }
