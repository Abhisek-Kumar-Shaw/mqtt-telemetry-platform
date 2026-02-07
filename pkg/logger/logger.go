package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Logger is an interface for logging (abstraction layer)
type Logger interface {
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
	WithError(err error) Logger
}

// logrusAdapter wraps logrus.Logger to implement Logger interface
type logrusAdapter struct {
	*logrus.Entry
}

// Debugf logs a debug message
func (l *logrusAdapter) Debugf(format string, args ...interface{}) {
	l.Entry.Debugf(format, args...)
}

// Infof logs an info message
func (l *logrusAdapter) Infof(format string, args ...interface{}) {
	l.Entry.Infof(format, args...)
}

// Warnf logs a warning message
func (l *logrusAdapter) Warnf(format string, args ...interface{}) {
	l.Entry.Warnf(format, args...)
}

// Errorf logs an error message
func (l *logrusAdapter) Errorf(format string, args ...interface{}) {
	l.Entry.Errorf(format, args...)
}

// Fatalf logs a fatal message and exits
func (l *logrusAdapter) Fatalf(format string, args ...interface{}) {
	l.Entry.Fatalf(format, args...)
}

// WithError returns a new logger with error context
func (l *logrusAdapter) WithError(err error) Logger {
	return &logrusAdapter{
		Entry: l.Entry.WithError(err),
	}
}

// NewLogger creates a new structured logger with JSON format
func NewLogger(level string) Logger {
	logrusLogger := logrus.New()

	// JSON formatter
	logrusLogger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		PrettyPrint:     false,
	})

	logrusLogger.SetOutput(os.Stdout)

	// Set log level
	switch level {
	case "debug":
		logrusLogger.SetLevel(logrus.DebugLevel)
	case "info":
		logrusLogger.SetLevel(logrus.InfoLevel)
	case "warn":
		logrusLogger.SetLevel(logrus.WarnLevel)
	case "error":
		logrusLogger.SetLevel(logrus.ErrorLevel)
	default:
		logrusLogger.SetLevel(logrus.InfoLevel)
	}

	return &logrusAdapter{
		Entry: logrus.NewEntry(logrusLogger),
	}
}

// NewLoggerWithEntry creates logger from existing logrus entry (useful for testing)
func NewLoggerWithEntry(entry *logrus.Entry) Logger {
	return &logrusAdapter{
		Entry: entry,
	}
}