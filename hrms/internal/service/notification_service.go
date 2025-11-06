package service

import (
	"context"

	"hrms/internal/config"
	"hrms/internal/kafka"
	"hrms/internal/models"

	log "github.com/sirupsen/logrus"
)

// NotificationService handles notifications
type NotificationService interface {
	SendSMS(ctx context.Context, sms *models.SMSRequest) error
	SendEmail(ctx context.Context, email *models.EmailRequest) error
}

type notificationService struct {
	producer kafka.Producer
	cfg      *config.Config
}

// NewNotificationService creates a new notification service
func NewNotificationService(producer kafka.Producer, cfg *config.Config) NotificationService {
	return &notificationService{
		producer: producer,
		cfg:      cfg,
	}
}

// SendSMS sends SMS notification
func (s *notificationService) SendSMS(ctx context.Context, sms *models.SMSRequest) error {
	if !s.cfg.HRMS.NotificationEnabled {
		log.Debug("Notifications disabled, skipping SMS")
		return nil
	}

	if err := s.producer.Publish(ctx, s.cfg.Kafka.Topics.SMSNotification, sms); err != nil {
		log.WithError(err).Error("Failed to publish SMS notification")
		return err
	}

	log.WithField("mobile", sms.MobileNumber).Debug("SMS notification sent")
	return nil
}

// SendEmail sends email notification
func (s *notificationService) SendEmail(ctx context.Context, email *models.EmailRequest) error {
	if !s.cfg.HRMS.NotificationEnabled {
		log.Debug("Notifications disabled, skipping email")
		return nil
	}

	if err := s.producer.Publish(ctx, s.cfg.Kafka.Topics.EmailNotification, email); err != nil {
		log.WithError(err).Error("Failed to publish email notification")
		return err
	}

	log.WithField("email", email.Email).Debug("Email notification sent")
	return nil
}
