package logger

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"
)

// Level represents the logging level
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

var (
	currentLevel = INFO
	logger       *log.Logger
)

func init() {
	logger = log.New(os. Stdout, "", 0)

	// Set level from environment
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		SetLevel(level)
	}
}

// SetLevel sets the logging level
func SetLevel(level string) {
	switch strings.ToUpper(level) {
	case "DEBUG":
		currentLevel = DEBUG
	case "INFO": 
		currentLevel = INFO
	case "WARN", "WARNING":
		currentLevel = WARN
	case "ERROR": 
		currentLevel = ERROR
	case "FATAL": 
		currentLevel = FATAL
	}
}

// formatMessage formats a log message with metadata
func formatMessage(level, message string, args ... interface{}) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	// Get caller info
	_, file, line, ok := runtime. Caller(2)
	caller := "unknown"
	if ok {
		parts := strings.Split(file, "/")
		if len(parts) > 0 {
			caller = fmt.Sprintf("%s:%d", parts[len(parts)-1], line)
		}
	}

	msg := fmt.Sprintf(message, args...)
	return fmt.Sprintf("%s [%s] [%s] %s", timestamp, level, caller, msg)
}

// Debug logs a debug message
func Debug(message string, args ...interface{}) {
	if currentLevel <= DEBUG {
		logger. Println(formatMessage("DEBUG", message, args...))
	}
}

// Debugf logs a debug message with formatting
func Debugf(format string, args ...interface{}) {
	Debug(format, args...)
}

// Info logs an info message
func Info(message string, args ...interface{}) {
	if currentLevel <= INFO {
		logger.Println(formatMessage("INFO ", message, args...))
	}
}

// Infof logs an info message with formatting
func Infof(format string, args ... interface{}) {
	Info(format, args...)
}

// Warn logs a warning message
func Warn(message string, args ... interface{}) {
	if currentLevel <= WARN {
		logger.Println(formatMessage("WARN ", message, args...))
	}
}

// Warnf logs a warning message with formatting
func Warnf(format string, args ...interface{}) {
	Warn(format, args...)
}

// Error logs an error message
func Error(message string, args ...interface{}) {
	if currentLevel <= ERROR {
		logger.Println(formatMessage("ERROR", message, args...))
	}
}

// Errorf logs an error message with formatting
func Errorf(format string, args ... interface{}) {
	Error(format, args...)
}

// Fatal logs a fatal message and exits
func Fatal(message string, args ...interface{}) {
	logger.Println(formatMessage("FATAL", message, args...))
	os.Exit(1)
}

// Fatalf logs a fatal message with formatting and exits
func Fatalf(format string, args ...interface{}) {
	Fatal(format, args...)
}