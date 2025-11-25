package services

import (
	"fmt"
	"time"

	"github.com/paymentplatform/notification-service/models"
	"github.com/paymentplatform/notification-service/utils"
	"gorm.io/gorm"
)

type NotificationService struct {
	db              *gorm.DB
	TemplateService *TemplateService
	whatsappService *WhatsAppService
	smsService      *SMSService
	emailService    *EmailService
	logger          *utils.Logger
}

func NewNotificationService(
	db *gorm.DB,
	templateService *TemplateService,
	whatsappService *WhatsAppService,
	smsService *SMSService,
	emailService *EmailService,
	logger *utils.Logger,
) *NotificationService {
	return &NotificationService{
		db:              db,
		TemplateService: templateService,
		whatsappService: whatsappService,
		smsService:      smsService,
		emailService:    emailService,
		logger:          logger,
	}
}

func (s *NotificationService) SendNotification(notification *models.Notification) error {
	s.logger.LogNotificationEvent(notification.ID, "SEND_STARTED", fmt.Sprintf("Channel=%s", notification.Channel))

	// Save notification to database
	if err := s.db.Create(notification).Error; err != nil {
		return fmt.Errorf("failed to save notification: %w", err)
	}

	// Record initial status
	s.recordDeliveryStatus(notification.ID, models.StatusPending, "Notification created")

	// Process based on channel
	var externalID string
	var err error

	switch notification.Channel {
	case models.ChannelWhatsApp:
		externalID, err = s.sendWhatsApp(notification)
	case models.ChannelSMS:
		externalID, err = s.sendSMS(notification)
	case models.ChannelEmail:
		externalID, err = s.sendEmail(notification)
	default:
		err = fmt.Errorf("unsupported channel: %s", notification.Channel)
	}

	if err != nil {
		s.handleSendFailure(notification, err)
		return err
	}

	// Update notification with external ID and sent status
	now := time.Now()
	notification.ExternalID = externalID
	notification.Status = models.StatusSent
	notification.SentAt = &now

	if err := s.db.Save(notification).Error; err != nil {
		s.logger.Errorf("Failed to update notification status: %v", err)
	}

	s.recordDeliveryStatus(notification.ID, models.StatusSent, "Notification sent successfully")
	s.logger.LogNotificationEvent(notification.ID, "SENT", fmt.Sprintf("ExternalID=%s", externalID))

	return nil
}

func (s *NotificationService) sendWhatsApp(notification *models.Notification) (string, error) {
	return s.whatsappService.SendMessage(notification.Recipient, notification.Message)
}

func (s *NotificationService) sendSMS(notification *models.Notification) (string, error) {
	return s.smsService.SendSMS(notification.Recipient, notification.Message)
}

func (s *NotificationService) sendEmail(notification *models.Notification) (string, error) {
	subject := notification.Subject
	if subject == "" {
		subject = "Notification from Payment Platform"
	}
	return s.emailService.SendEmail(notification.Recipient, subject, notification.Message)
}

func (s *NotificationService) handleSendFailure(notification *models.Notification, err error) {
	s.logger.LogNotificationEvent(notification.ID, "SEND_FAILED", err.Error())

	now := time.Now()
	notification.Status = models.StatusFailed
	notification.FailedAt = &now
	notification.ErrorMessage = err.Error()
	notification.RetryCount++

	if err := s.db.Save(notification).Error; err != nil {
		s.logger.Errorf("Failed to update notification failure: %v", err)
	}

	s.recordDeliveryStatus(notification.ID, models.StatusFailed, err.Error())

	// Schedule retry if under max retries
	if notification.RetryCount < notification.MaxRetries {
		s.scheduleRetry(notification)
	}
}

func (s *NotificationService) scheduleRetry(notification *models.Notification) {
	// Exponential backoff: 1min, 5min, 15min
	delays := []time.Duration{
		1 * time.Minute,
		5 * time.Minute,
		15 * time.Minute,
	}

	var delay time.Duration
	if notification.RetryCount-1 < len(delays) {
		delay = delays[notification.RetryCount-1]
	} else {
		delay = delays[len(delays)-1]
	}

	retryAt := time.Now().Add(delay)
	notification.ScheduledAt = &retryAt
	notification.Status = models.StatusRetrying

	if err := s.db.Save(notification).Error; err != nil {
		s.logger.Errorf("Failed to schedule retry: %v", err)
		return
	}

	s.logger.LogNotificationEvent(notification.ID, "RETRY_SCHEDULED", fmt.Sprintf("RetryAt=%s", retryAt))
}

func (s *NotificationService) recordDeliveryStatus(notificationID string, status models.NotificationStatus, message string) {
	deliveryStatus := &models.DeliveryStatus{
		NotificationID: notificationID,
		Status:         status,
		StatusMessage:  message,
	}

	if err := s.db.Create(deliveryStatus).Error; err != nil {
		s.logger.Errorf("Failed to record delivery status: %v", err)
	}
}

func (s *NotificationService) GetNotification(id string) (*models.Notification, error) {
	var notification models.Notification
	if err := s.db.First(&notification, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("notification not found: %w", err)
	}
	return &notification, nil
}

func (s *NotificationService) GetDeliveryStatus(notificationID string) ([]models.DeliveryStatus, error) {
	var statuses []models.DeliveryStatus
	if err := s.db.Where("notification_id = ?", notificationID).Order("timestamp DESC").Find(&statuses).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch delivery status: %w", err)
	}
	return statuses, nil
}

func (s *NotificationService) ProcessPendingRetries() error {
	var notifications []models.Notification
	now := time.Now()

	if err := s.db.Where("status = ? AND scheduled_at <= ?", models.StatusRetrying, now).Find(&notifications).Error; err != nil {
		return fmt.Errorf("failed to fetch pending retries: %w", err)
	}

	s.logger.Infof("Processing %d pending retries", len(notifications))

	for _, notification := range notifications {
		if err := s.SendNotification(&notification); err != nil {
			s.logger.Errorf("Failed to retry notification %s: %v", notification.ID, err)
		}
	}

	return nil
}
