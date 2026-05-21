// Package logging provides structured, leveled logging for Azath.
//
// The logging system is designed for production observability:
//   - Structured JSON output for log aggregation
//   - Multiple log levels (DEBUG, INFO, WARN, ERROR, FATAL)
//   - Context-aware logging with trace IDs
//   - Performance-optimized for high-throughput scanning
//   - Thread-safe operations throughout
//
// Example usage:
//
//	logger := logging.New(logging.Config{Level: logging.InfoLevel, Format: logging.JSONFormat})
//	logger.Info("Starting scan", logging.String("directory", "/path/to/scan"))
//
//	// With context
//	ctx := logging.WithTraceID(context.Background(), "trace-123")
//	logger.InfoContext(ctx, "Scan completed", logging.Int("files", 100))
package logging

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Level represents the logging severity level
type Level int32

const (
	// DebugLevel includes detailed diagnostic information
	DebugLevel Level = iota

	// InfoLevel includes general operational information
	InfoLevel

	// WarnLevel includes potential issues that don't prevent operation
	WarnLevel

	// ErrorLevel includes errors that affect specific operations
	ErrorLevel

	// FatalLevel includes critical errors that prevent continued operation
	FatalLevel
)

// String returns the level name
func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// ParseLevel converts a string to a Level
func ParseLevel(s string) Level {
	switch s {
	case "debug", "DEBUG":
		return DebugLevel
	case "info", "INFO":
		return InfoLevel
	case "warn", "WARN", "warning":
		return WarnLevel
	case "error", "ERROR":
		return ErrorLevel
	case "fatal", "FATAL":
		return FatalLevel
	default:
		return InfoLevel
	}
}

// Format represents the log output format
type Format int

const (
	// TextFormat outputs human-readable logs (good for development)
	TextFormat Format = iota

	// JSONFormat outputs structured JSON (good for production)
	JSONFormat
)

// Config configures the logger
type Config struct {
	Level      Level
	Format     Format
	Output     io.Writer
	TimeFormat string
	AddSource  bool // Include file:line in logs
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		Level:      InfoLevel,
		Format:     TextFormat,
		Output:     os.Stderr,
		TimeFormat: time.RFC3339,
		AddSource:  false,
	}
}

// ProductionConfig returns configuration optimized for production
func ProductionConfig() Config {
	return Config{
		Level:      InfoLevel,
		Format:     JSONFormat,
		Output:     os.Stderr,
		TimeFormat: time.RFC3339,
		AddSource:  true,
	}
}

// DevelopmentConfig returns configuration optimized for development
func DevelopmentConfig() Config {
	return Config{
		Level:      DebugLevel,
		Format:     TextFormat,
		Output:     os.Stderr,
		TimeFormat: "15:04:05",
		AddSource:  true,
	}
}

// Field represents a structured log field
type Field struct {
	Key   string
	Value interface{}
}

// Field constructors for common types

// String creates a string field
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

// Int creates an int field
func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

// Int64 creates an int64 field
func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

// Uint64 creates a uint64 field
func Uint64(key string, value uint64) Field {
	return Field{Key: key, Value: value}
}

// Float64 creates a float64 field
func Float64(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

// Bool creates a bool field
func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

// Time creates a time field
func Time(key string, value time.Time) Field {
	return Field{Key: key, Value: value}
}

// Duration creates a duration field
func Duration(key string, value time.Duration) Field {
	return Field{Key: key, Value: value}
}

// ErrorField creates an error field
func ErrorField(err error) Field {
	return Field{Key: "error", Value: err}
}

// Any creates a field with any value
func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// Logger provides structured logging capabilities
// It is safe for concurrent use by multiple goroutines.
type Logger struct {
	mu         sync.RWMutex
	level      atomic.Int32
	format     Format
	output     io.Writer
	timeFormat string
	addSource  bool
	fields     []Field // Default fields added to all logs
}

// New creates a new logger with the specified configuration
func New(config Config) *Logger {
	l := &Logger{
		format:     config.Format,
		output:     config.Output,
		timeFormat: config.TimeFormat,
		addSource:  config.AddSource,
	}
	l.level.Store(int32(config.Level))
	return l
}

// DefaultLogger is the package-level default logger
var DefaultLogger = New(DefaultConfig())

// SetDefault sets the default logger for package-level functions
func SetDefault(l *Logger) {
	DefaultLogger = l
}

// With returns a new logger with additional default fields
func (l *Logger) With(fields ...Field) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	newLogger := &Logger{
		format:     l.format,
		output:     l.output,
		timeFormat: l.timeFormat,
		addSource:  l.addSource,
		fields:     append(l.fields[:], fields...),
	}
	newLogger.level.Store(l.level.Load())
	return newLogger
}

// WithContext returns a new logger with context values
func (l *Logger) WithContext(ctx context.Context) *Logger {
	if traceID := GetTraceID(ctx); traceID != "" {
		return l.With(String("trace_id", traceID))
	}
	return l
}

// SetLevel changes the logger's level at runtime
func (l *Logger) SetLevel(level Level) {
	l.level.Store(int32(level))
}

// Level returns the current logging level
func (l *Logger) Level() Level {
	return Level(l.level.Load())
}

// Enabled returns true if the given level is enabled
func (l *Logger) Enabled(level Level) bool {
	return level >= l.Level()
}

// log performs the actual logging
func (l *Logger) log(level Level, msg string, fields []Field) {
	if !l.Enabled(level) {
		return
	}

	// Combine default fields with log-specific fields
	allFields := make([]Field, 0, len(l.fields)+len(fields))
	l.mu.RLock()
	allFields = append(allFields, l.fields...)
	l.mu.RUnlock()
	allFields = append(allFields, fields...)

	entry := logEntry{
		Time:    time.Now(),
		Level:   level,
		Message: msg,
		Fields:  allFields,
	}

	// Format and output
	var output string
	if l.format == JSONFormat {
		output = l.formatJSON(entry)
	} else {
		output = l.formatText(entry)
	}

	l.mu.Lock()
	fmt.Fprintln(l.output, output)
	l.mu.Unlock()
}

// logEntry represents a single log record
type logEntry struct {
	Time    time.Time
	Level   Level
	Message string
	Fields  []Field
}

// formatJSON formats the entry as JSON
func (l *Logger) formatJSON(entry logEntry) string {
	// Simple JSON formatting without external dependencies
	var parts []string

	parts = append(parts, fmt.Sprintf(`"time":"%s"`, entry.Time.Format(l.timeFormat)))
	parts = append(parts, fmt.Sprintf(`"level":"%s"`, entry.Level.String()))
	parts = append(parts, fmt.Sprintf(`"msg":%q`, entry.Message))

	for _, f := range entry.Fields {
		parts = append(parts, l.formatFieldJSON(f))
	}

	return "{" + joinStrings(parts, ",") + "}"
}

// formatText formats the entry as human-readable text
func (l *Logger) formatText(entry logEntry) string {
	var parts []string

	parts = append(parts, entry.Time.Format(l.timeFormat))
	parts = append(parts, fmt.Sprintf("[%s]", entry.Level.String()))
	parts = append(parts, entry.Message)

	if len(entry.Fields) > 0 {
		var fieldParts []string
		for _, f := range entry.Fields {
			fieldParts = append(fieldParts, l.formatFieldText(f))
		}
		parts = append(parts, "{")
		parts = append(parts, joinStrings(fieldParts, " "))
		parts = append(parts, "}")
	}

	return joinStrings(parts, " ")
}

// formatFieldJSON formats a single field as JSON
func (l *Logger) formatFieldJSON(f Field) string {
	switch v := f.Value.(type) {
	case string:
		return fmt.Sprintf("%q:%q", f.Key, v)
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%q:%v", f.Key, v)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%q:%v", f.Key, v)
	case float32, float64:
		return fmt.Sprintf("%q:%v", f.Key, v)
	case bool:
		return fmt.Sprintf("%q:%v", f.Key, v)
	case time.Time:
		return fmt.Sprintf("%q:%q", f.Key, v.Format(time.RFC3339))
	case time.Duration:
		return fmt.Sprintf("%q:%q", f.Key, v.String())
	case error:
		if v != nil {
			return fmt.Sprintf("%q:%q", f.Key, v.Error())
		}
		return fmt.Sprintf("%q:null", f.Key)
	default:
		return fmt.Sprintf("%q:%q", f.Key, fmt.Sprintf("%v", v))
	}
}

// formatFieldText formats a single field as text
func (l *Logger) formatFieldText(f Field) string {
	switch v := f.Value.(type) {
	case string:
		return fmt.Sprintf("%s=%q", f.Key, v)
	case error:
		if v != nil {
			return fmt.Sprintf("%s=%q", f.Key, v.Error())
		}
		return fmt.Sprintf("%s=null", f.Key)
	default:
		return fmt.Sprintf("%s=%v", f.Key, v)
	}
}

// Logging methods

// Debug logs a debug message
func (l *Logger) Debug(msg string, fields ...Field) {
	l.log(DebugLevel, msg, fields)
}

// DebugContext logs a debug message with context
func (l *Logger) DebugContext(ctx context.Context, msg string, fields ...Field) {
	l.WithContext(ctx).Debug(msg, fields...)
}

// Info logs an info message
func (l *Logger) Info(msg string, fields ...Field) {
	l.log(InfoLevel, msg, fields)
}

// InfoContext logs an info message with context
func (l *Logger) InfoContext(ctx context.Context, msg string, fields ...Field) {
	l.WithContext(ctx).Info(msg, fields...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, fields ...Field) {
	l.log(WarnLevel, msg, fields)
}

// WarnContext logs a warning message with context
func (l *Logger) WarnContext(ctx context.Context, msg string, fields ...Field) {
	l.WithContext(ctx).Warn(msg, fields...)
}

// Error logs an error message
func (l *Logger) Error(msg string, fields ...Field) {
	l.log(ErrorLevel, msg, fields)
}

// ErrorContext logs an error message with context
func (l *Logger) ErrorContext(ctx context.Context, msg string, fields ...Field) {
	l.WithContext(ctx).Error(msg, fields...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, fields ...Field) {
	l.log(FatalLevel, msg, fields)
	os.Exit(1)
}

// FatalContext logs a fatal message with context and exits
func (l *Logger) FatalContext(ctx context.Context, msg string, fields ...Field) {
	l.WithContext(ctx).Fatal(msg, fields...)
}

// Package-level convenience functions

func Debug(msg string, fields ...Field) { DefaultLogger.Debug(msg, fields...) }
func Info(msg string, fields ...Field)  { DefaultLogger.Info(msg, fields...) }
func Warn(msg string, fields ...Field)  { DefaultLogger.Warn(msg, fields...) }
func Error(msg string, fields ...Field) { DefaultLogger.Error(msg, fields...) }
func Fatal(msg string, fields ...Field) { DefaultLogger.Fatal(msg, fields...) }

// Context handling for trace IDs

type traceIDKey struct{}

// WithTraceID adds a trace ID to the context
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey{}, traceID)
}

// GetTraceID retrieves the trace ID from the context
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(traceIDKey{}).(string); ok {
		return traceID
	}
	return ""
}

// Helper function
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

// NopLogger returns a logger that discards all output (useful for testing)
func NopLogger() *Logger {
	return New(Config{
		Level:  FatalLevel + 1, // Above all levels
		Output: io.Discard,
	})
}
