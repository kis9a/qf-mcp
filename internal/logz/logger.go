// Package logz provides structured logging using zerolog.
package logz

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Logger is the global structured logger instance
var Logger zerolog.Logger

// Init initializes the global logger with stderr output
// Stdout is reserved for MCP protocol communication
func Init() {
	// Configure zerolog to output to stderr only
	output := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
	}

	// Create logger with timestamp and caller information
	Logger = zerolog.New(output).
		With().
		Timestamp().
		Caller().
		Logger()

	// Set global logger
	log.Logger = Logger

	Logger.Info().Msg("Logger initialized")
}

func GetLogger() *zerolog.Logger {
	return &Logger
}

func Debug(msg string) {
	Logger.Debug().Msg(msg)
}

func Info(msg string) {
	Logger.Info().Msg(msg)
}

func Warn(msg string) {
	Logger.Warn().Msg(msg)
}

func Error(msg string) {
	Logger.Error().Msg(msg)
}

func InitLogger() {
	Init()
}
