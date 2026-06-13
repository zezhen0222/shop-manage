// Package logger initializes a global zerolog instance with configurable level and format.
package logger

import (
	"io"
	"os"

	"github.com/rs/zerolog"
)

// Init creates and returns a zerolog.Logger.
// level: debug, info, warn, error (defaults to debug).
// format: "json" for structured output, anything else for human-readable console output.
func Init(level, format string) zerolog.Logger {
	zerolog.SetGlobalLevel(parseLevel(level))

	var output io.Writer
	if format == "json" {
		output = os.Stdout
	} else {
		output = zerolog.ConsoleWriter{Out: os.Stdout}
	}

	return zerolog.New(output).With().Timestamp().Logger()
}

// parseLevel converts a string level name to the corresponding zerolog.Level.
func parseLevel(level string) zerolog.Level {
	switch level {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.DebugLevel
	}
}
