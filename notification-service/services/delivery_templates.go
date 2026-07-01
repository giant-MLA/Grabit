package services

import (
	"github.com/paymentplatform/notification-service/models"
	"gorm.io/gorm"
)

// SeedDeliveryTemplates inserts the default WhatsApp / SMS templates the
// dash_ride package-delivery flow expects. Called once at startup; uses
// upsert semantics so re-runs don't duplicate rows.
//
// Template variables use go-template style ({{.Name}}).
func SeedDeliveryTemplates(db *gorm.DB, templateSvc *TemplateService) error {
	templates := []models.NotificationTemplate{
		{
			Name:        "package_created_sender",
			Channel:     models.ChannelWhatsApp,
			Subject:     "Package booked",
			Template:    "Hi! Your package {{.TrackingNumber}} is booked. We'll let you know once a driver picks it up. — DashRide",
			Description: "Sent to sender immediately after package is reserved",
			Active:      true,
		},
		{
			Name:        "package_created_recipient",
			Channel:     models.ChannelSMS,
			Subject:     "You have a package coming",
			Template:    "Hi {{.RecipientName}}, a package is on its way to you (tracking {{.TrackingNumber}}). The driver will message you on arrival. — DashRide",
			Description: "Sent to recipient phone at package creation",
			Active:      true,
		},
		{
			Name:        "package_driver_assigned",
			Channel:     models.ChannelWhatsApp,
			Subject:     "Driver assigned",
			Template:    "Driver {{.DriverName}} ({{.DriverPhone}}) is on the way to pick up your package {{.TrackingNumber}}. — DashRide",
			Description: "Sent to sender when a driver accepts the package",
			Active:      true,
		},
		{
			Name:        "package_picked_up",
			Channel:     models.ChannelWhatsApp,
			Subject:     "Package picked up",
			Template:    "Driver {{.DriverName}} has picked up your package {{.TrackingNumber}}. Track at dashride://package/{{.TrackingNumber}} — DashRide",
			Description: "Sent to sender when driver marks PICKED_UP",
			Active:      true,
		},
		{
			Name:        "package_in_transit_recipient",
			Channel:     models.ChannelSMS,
			Subject:     "Your package is on its way",
			Template:    "Your package {{.TrackingNumber}} is in transit. ETA: {{.DeliveryEtaMinutes}} min. — DashRide",
			Description: "Sent to recipient while package is moving",
			Active:      true,
		},
		{
			Name:        "package_out_for_delivery",
			Channel:     models.ChannelSMS,
			Subject:     "Arriving soon",
			Template:    "Your package {{.TrackingNumber}} is out for delivery. Driver {{.DriverName}} will arrive shortly. — DashRide",
			Description: "Sent to recipient at OUT_FOR_DELIVERY",
			Active:      true,
		},
		{
			Name:        "package_delivered_recipient",
			Channel:     models.ChannelWhatsApp,
			Subject:     "Package delivered — please scan QR",
			Template:    "Your package {{.TrackingNumber}} has been delivered by {{.DriverName}}. Please scan the QR code on the package to release payment. — DashRide",
			Description: "Sent to recipient at DELIVERED; prompts QR scan",
			Active:      true,
		},
		{
			Name:        "package_qr_scanned_sender",
			Channel:     models.ChannelWhatsApp,
			Subject:     "Payment released",
			Template:    "Package {{.TrackingNumber}} delivered and verified. Delivery cost {{.Currency}} {{.DeliveryCost}} sent to driver {{.DriverName}}. — DashRide",
			Description: "Sent to sender at QR_SCANNED",
			Active:      true,
		},
		{
			Name:        "package_qr_scanned_driver",
			Channel:     models.ChannelWhatsApp,
			Subject:     "Payout sent",
			Template:    "You received {{.Currency}} {{.DeliveryCost}} for package {{.TrackingNumber}}. Funds are now in your wallet. — DashRide",
			Description: "Sent to driver at QR_SCANNED — payout confirmation",
			Active:      true,
		},
		{
			Name:        "package_cancelled_sender",
			Channel:     models.ChannelWhatsApp,
			Subject:     "Package cancelled",
			Template:    "Your package {{.TrackingNumber}} has been cancelled. Refund of {{.Currency}} {{.RefundAmount}} is on its way to your wallet. — DashRide",
			Description: "Sent to sender on cancellation",
			Active:      true,
		},
	}

	for _, t := range templates {
		var existing models.NotificationTemplate
		if err := db.Where("name = ?", t.Name).First(&existing).Error; err == nil {
			// Already exists — skip (don't overwrite operator edits).
			continue
		}
		if err := db.Create(&t).Error; err != nil {
			return err
		}
		// Drop the in-memory cache so the new template is picked up immediately.
		if templateSvc != nil {
			templateSvc.ClearCache()
		}
	}
	return nil
}