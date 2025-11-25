package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	logger *log.Logger
}

func NewLogger() *Logger {
	return &Logger{
		logger: log.New(os.Stdout, "[NOTIFICATION-SERVICE] ", log.LstdFlags|log.Lshortfile),
	}
}

func (l *Logger) Info(message string) {
	l.logger.Printf("[INFO] %s", message)
}

func (l *Logger) Infof(format string, args ...interface{}) {
	l.logger.Printf("[INFO] "+format, args...)
}

func (l *Logger) Error(message string) {
	l.logger.Printf("[ERROR] %s", message)
}

func (l *Logger) Errorf(format string, args ...interface{}) {
	l.logger.Printf("[ERROR] "+format, args...)
}

func (l *Logger) Warn(message string) {
	l.logger.Printf("[WARN] %s", message)
}

func (l *Logger) Warnf(format string, args ...interface{}) {
	l.logger.Printf("[WARN] "+format, args...)
}

func (l *Logger) Debug(message string) {
	l.logger.Printf("[DEBUG] %s", message)
}

func (l *Logger) Debugf(format string, args ...interface{}) {
	l.logger.Printf("[DEBUG] "+format, args...)
}

func (l *Logger) LogNotificationEvent(notificationID, event, details string) {
	timestamp := time.Now().Format(time.RFC3339)
	l.logger.Printf("[NOTIFICATION] [%s] ID=%s Event=%s Details=%s", timestamp, notificationID, event, details)
}

func (l *Logger) LogError(err error, context string) {
	if err != nil {
		l.logger.Printf("[ERROR] Context=%s Error=%v", context, err)
	}
}

func (l *Logger) LogMetric(metric string, value interface{}) {
	l.logger.Printf("[METRIC] %s=%v", metric, value)
}

func FormatError(context string, err error) string {
	return fmt.Sprintf("%s: %v", context, err)
}
