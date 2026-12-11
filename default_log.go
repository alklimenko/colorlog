package colorlog

import "io"

var defaultLog = New()

// Fatal logs a fatal message with the default logger.
// Unlike log.Fatal, it does not terminate the program.
func Fatal(text string) {
	defaultLog.Fatal(text)
}

// Fatalf formats and logs a fatal message with the default logger.
// It does not terminate the program.
func Fatalf(format string, args ...any) {
	defaultLog.Fatalf(format, args...)
}

// Error logs an error message with the default logger.
func Error(text string) {
	defaultLog.Error(text)
}

// Errorf formats and logs an error message with the default logger.
func Errorf(format string, args ...any) {
	defaultLog.Errorf(format, args...)
}

// Warn logs a warning message with the default logger.
func Warn(text string) {
	defaultLog.Warn(text)
}

// Warnf formats and logs a warning message with the default logger.
func Warnf(format string, args ...any) {
	defaultLog.Warnf(format, args...)
}

// Info logs an info message with the default logger.
func Info(text string) {
	defaultLog.Info(text)
}

// Infof formats and logs an info message with the default logger.
func Infof(format string, args ...any) {
	defaultLog.Infof(format, args...)
}

// Debug logs a debug message with the default logger.
func Debug(text string) {
	defaultLog.Debug(text)
}

// Debugf formats and logs a debug message with the default logger.
func Debugf(format string, args ...any) {
	defaultLog.Debugf(format, args...)
}

// WithConfig copies cfg into the default logger.
func WithConfig(cfg *Config) {
	defaultLog.WithConfig(cfg)
}

// WithOut sets the output of the default logger.
func WithOut(iow io.Writer) {
	defaultLog.WithOut(iow)
}

// WithMask adds a mask to the default logger.
func WithMask(mask string) {
	defaultLog.WithMask(mask)
}

// WithDoubleLogInStd enables or disables duplicating the default logger's
// messages to stdout.
func WithDoubleLogInStd(double bool) {
	defaultLog.WithDoubleLogInStd(double)
}

// WithLogLevel sets the minimum severity of the default logger.
func WithLogLevel(level LogLevel) {
	defaultLog.WithLogLevel(level)
}

// WithDefaultDarkConfig switches the default logger to the dark theme.
func WithDefaultDarkConfig() {
	defaultLog.WithDefaultDarkConfig()
}

// WithDefaultLightConfig switches the default logger to the light theme.
func WithDefaultLightConfig() {
	defaultLog.WithDefaultLightConfig()
}
