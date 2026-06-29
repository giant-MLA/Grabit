package services

import (
	"context"
	"time"

	"github.com/paymentplatform/notification-service/models"
	"github.com/paymentplatform/notification-service/utils"
	"gorm.io/gorm"
)

// RunRetryLoop wakes every `interval` to retry RETRYING notifications whose
// ScheduledAt has passed. Replaces the previously orphaned
// ProcessPendingRetries that no one scheduled.
func RunRetryLoop(ctx context.Context, db *gorm.DB, svc *NotificationService, logger *utils.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := runOnce(ctx, db, svc, logger); err != nil {
				logger.Errorf("retry loop error: %v", err)
			}
		}
	}
}

func runOnce(ctx context.Context, db *gorm.DB, svc *NotificationService, logger *utils.Logger) error {
	var notifications []models.Notification
	now := time.Now()
	if err := db.WithContext(ctx).
		Where("status = ? AND scheduled_at <= ?", models.StatusRetrying, now).
		Find(&notifications).Error; err != nil {
		return err
	}
	for i := range notifications {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n := notifications[i]
		logger.Infof("retrying notification %s (attempt %d/%d)", n.ID, n.RetryCount+1, n.MaxRetries)
		if err := svc.SendNotification(&n); err != nil {
			logger.Errorf("retry failed for %s: %v", n.ID, err)
		}
	}
	return nil
}
