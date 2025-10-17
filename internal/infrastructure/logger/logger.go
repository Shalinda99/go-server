package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New creates a new logger with the specified level and format
func New(level, format string) (*zap.Logger, error) {
	var config zap.Config

	// Set log level
	var logLevel zap.AtomicLevel
	switch level {
	case "debug":
		logLevel = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		logLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		logLevel = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		logLevel = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		logLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// Set log format
	switch format {
	case "json":
		config = zap.NewProductionConfig()
		config.Level = logLevel
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	case "console":
		config = zap.NewDevelopmentConfig()
		config.Level = logLevel
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	default:
		config = zap.NewProductionConfig()
		config.Level = logLevel
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	// Build logger
	return config.Build()
}

// WithFields adds structured fields to the logger
func WithFields(logger *zap.Logger, fields ...zap.Field) *zap.Logger {
	return logger.With(fields...)
}

// Named returns a logger with the specified name
func Named(logger *zap.Logger, name string) *zap.Logger {
	return logger.Named(name)
}

// Sugar returns a sugared logger
func Sugar(logger *zap.Logger) *zap.SugaredLogger {
	return logger.Sugar()
}
