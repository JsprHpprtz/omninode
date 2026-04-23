package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Logger is a simple structured logger.
type Logger struct {
	level string
}

// New creates a logger with the given level.
func New() *Logger {
	lvl := os.Getenv("OMNI_LOG_LEVEL")
	if lvl == "" {
		lvl = "info"
	}
	return &Logger{level: lvl}
}

// Info logs an info message.
func (l *Logger) Info(format string, args ...interface{}) {
	if l.level == "error" {
		return
	}
	l.log("INFO", format, args...)
}

// Error logs an error message.
func (l *Logger) Error(format string, args ...interface{}) {
	l.log("ERROR", format, args...)
}

// Fatal logs a fatal message and exits.
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.log("FATAL", format, args...)
	os.Exit(1)
}

func (l *Logger) log(level, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02T15:04:05.000")
	msg := fmt.Sprintf(format, args...)
	log.Printf("[%s] %s: %s", timestamp, level, msg)
}
