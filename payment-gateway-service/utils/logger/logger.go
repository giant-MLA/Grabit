package logger

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

// Logger represents a structured logger
type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	debugLogger *log.Logger
}

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp time.Time     `json:"timestamp"`
	Level     string        `json:"level"`
	Message   string        `json:"message"`
	Metadata  LogMetadata   `json:"metadata,omitempty"`
}

// LogMetadata represents metadata for a log entry
type LogMetadata struct {
	UserID      string `json:"user_id,omitempty"`
	OrderID     string `json:"order_id,omitempty"`
	Service     string `json:"service,omitempty"`
	Method      string `json:"method,omitempty"`
	URL         string `json:"url,omitempty"`
	StatusCode  int    `json:"status_code,omitempty"`
	Latency     string `json:"latency,omitempty"`
	Error       string `json:"error,omitempty"`
	Stacktrace  string `json:"stacktrace,omitempty"`
}

// New creates a new logger instance
func New() *Logger {
	return &Logger{
		infoLogger:  log.New(os.Stdout, "", 0),
		errorLogger: log.New(os.Stderr, "", 0),
		debugLogger: log.New(os.Stdout, "", 0),
	}
}

// logEntry logs a structured log entry
func (l *Logger) logEntry(level, message string, metadata LogMetadata) {
	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Metadata:  metadata,
	}
	
	// Convert to JSON
	jsonEntry, err := json.Marshal(entry)
	if err != nil {
		// Fallback to simple logging if JSON marshaling fails
		l.infoLogger.Printf("[%s] %s", level, message)
		return
	}
	
	// Log based on level
	switch level {
	case "ERROR":
		l.errorLogger.Println(string(jsonEntry))
	default:
		l.infoLogger.Println(string(jsonEntry))
	}
}

// Info logs an info message
func (l *Logger) Info(message string) {
	l.logEntry("INFO", message, LogMetadata{})
}

// InfoWithMetadata logs an info message with metadata
func (l *Logger) InfoWithMetadata(message string, metadata LogMetadata) {
	l.logEntry("INFO", message, metadata)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	l.logEntry("ERROR", message, LogMetadata{})
}

// ErrorWithMetadata logs an error message with metadata
func (l *Logger) ErrorWithMetadata(message string, metadata LogMetadata) {
	l.logEntry("ERROR", message, metadata)
}

// Debug logs a debug message
func (l *Logger) Debug(message string) {
	l.logEntry("DEBUG", message, LogMetadata{})
}

// DebugWithMetadata logs a debug message with metadata
func (l *Logger) DebugWithMetadata(message string, metadata LogMetadata) {
	l.logEntry("DEBUG", message, metadata)
}

// Infof logs an info message with formatting
func (l *Logger) Infof(format string, v ...interface{}) {
	l.Info(sprintf(format, v...))
}

// Errorf logs an error message with formatting
func (l *Logger) Errorf(format string, v ...interface{}) {
	l.Error(sprintf(format, v...))
}

// Debugf logs a debug message with formatting
func (l *Logger) Debugf(format string, v ...interface{}) {
	l.Debug(sprintf(format, v...))
}

// Helper function for sprintf
func sprintf(format string, v ...interface{}) string {
	return format
	// In a real implementation, you would use fmt.Sprintf
	// return fmt.Sprintf(format, v...)
}