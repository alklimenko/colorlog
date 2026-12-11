// Package colorlog provides a small logger with ANSI-colored output.
//
// The logger is intended for human-readable logs. It is safe for concurrent
// use: every exported method may be called from multiple goroutines.
package colorlog

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// ANSI escape sequences for text styles.
const (
	TextRed          = "\033[31m"
	TextGreen        = "\033[32m"
	TextYellow       = "\033[33m"
	TextBlue         = "\033[34m"
	TextMagenta      = "\033[35m"
	TextCyan         = "\033[36m"
	TextGray         = "\033[37m"
	TextLightRed     = "\033[91m"
	TextLightGreen   = "\033[92m"
	TextLightYellow  = "\033[93m"
	TextLightBlue    = "\033[94m"
	TextLightMagenta = "\033[95m"
	TextLightCyan    = "\033[96m"
	TextWhite        = "\033[97m"
	TextReset        = "\033[0m"
	TextBold         = "\033[1m"
	TextItalic       = "\033[3m"
	TextUnder        = "\033[4m"
	TextBlink        = "\033[5m"
)

// LogLevel is the minimum severity that is written to the output.
// LogLevelDebug writes everything; LogLevelFatal writes only fatal messages.
type LogLevel int

// Log levels ordered from the least to the most severe.
const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
	LogLevelFatal
)

// Config содержит ASCII-коды для оформления элементов лога.
type Config struct {
	Date           string
	Time           string
	Fatal          string
	Error          string
	Warn           string
	Info           string
	Debug          string
	DoubleLogInStd bool
	LogLevel       LogLevel
}

var (
	defaultDarkConfig = Config{
		Date:  TextBold + TextLightBlue,
		Time:  TextLightCyan,
		Fatal: TextBold + TextItalic + TextLightMagenta,
		Error: TextBold + TextLightRed,
		Warn:  TextBold + TextLightYellow,
		Info:  TextLightGreen,
		Debug: TextGray,
	}
	defaultLightConfig = Config{
		Date:  TextBold + TextCyan,
		Time:  TextCyan,
		Fatal: TextBold + TextItalic + TextLightMagenta,
		Error: TextBold + TextLightRed,
		Warn:  TextBold + TextYellow,
		Info:  TextGreen,
		Debug: TextGray,
	}
)

// ColorLog is a concurrent-safe colored logger.
//
// Its zero value is not usable; create an instance with New.
type ColorLog struct {
	mu    sync.Mutex
	out   io.Writer
	cfg   Config
	date  time.Time
	masks []string
}

// New returns a logger with the dark default configuration writing to stdout.
func New() *ColorLog {
	return &ColorLog{
		cfg: defaultDarkConfig,
		out: os.Stdout,
	}
}

// WithOut sets the log destination. A nil writer selects os.Stderr.
// The logger never closes the writer.
func (c *ColorLog) WithOut(iow io.Writer) *ColorLog {
	c.mu.Lock()
	defer c.mu.Unlock()

	if iow == nil {
		iow = os.Stderr
	}
	c.out = iow
	return c
}

// WithConfig copies cfg into the logger. Later changes to cfg do not affect
// the logger and, conversely, the logger never mutates the caller's config.
// A nil config is ignored.
func (c *ColorLog) WithConfig(cfg *Config) *ColorLog {
	if cfg == nil {
		return c
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cfg = *cfg
	return c
}

// WithDoubleLogInStd enables or disables duplicating every message to stdout.
// It only changes the current logger.
func (c *ColorLog) WithDoubleLogInStd(double bool) *ColorLog {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cfg.DoubleLogInStd = double
	return c
}

// WithLogLevel sets the minimum severity written by this logger.
// It only changes the current logger.
func (c *ColorLog) WithLogLevel(level LogLevel) *ColorLog {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cfg.LogLevel = level
	return c
}

// WithDefaultDarkConfig replaces the current styles with the dark defaults.
// The log level and DoubleLogInStd are reset as well.
func (c *ColorLog) WithDefaultDarkConfig() *ColorLog {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cfg = defaultDarkConfig
	return c
}

// WithDefaultLightConfig replaces the current styles with the light defaults.
// The log level and DoubleLogInStd are reset as well.
func (c *ColorLog) WithDefaultLightConfig() *ColorLog {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cfg = defaultLightConfig
	return c
}

// Fatal logs a message with the fatal style.
//
// Unlike log.Fatal from the standard library, it does not terminate the
// program. Callers that need to stop execution must do so themselves.
func (c *ColorLog) Fatal(text string) {
	c.log(LogLevelFatal, text)
}

// Fatalf formats and logs a message with the fatal style.
// It does not terminate the program.
func (c *ColorLog) Fatalf(format string, args ...any) {
	c.log(LogLevelFatal, fmt.Sprintf(format, args...))
}

// Error logs a message with the error style unless the log level is higher
// than LogLevelError.
func (c *ColorLog) Error(text string) {
	c.log(LogLevelError, text)
}

// Errorf formats and logs a message with the error style.
func (c *ColorLog) Errorf(format string, args ...any) {
	c.log(LogLevelError, fmt.Sprintf(format, args...))
}

// Warn logs a message with the warning style unless the log level is higher
// than LogLevelWarn.
func (c *ColorLog) Warn(text string) {
	c.log(LogLevelWarn, text)
}

// Warnf formats and logs a message with the warning style.
func (c *ColorLog) Warnf(format string, args ...any) {
	c.log(LogLevelWarn, fmt.Sprintf(format, args...))
}

// Info logs a message with the info style unless the log level is higher
// than LogLevelInfo.
func (c *ColorLog) Info(text string) {
	c.log(LogLevelInfo, text)
}

// Infof formats and logs a message with the info style.
func (c *ColorLog) Infof(format string, args ...any) {
	c.log(LogLevelInfo, fmt.Sprintf(format, args...))
}

// Debug logs a message with the debug style unless the log level is higher
// than LogLevelDebug.
func (c *ColorLog) Debug(text string) {
	c.log(LogLevelDebug, text)
}

// Debugf formats and logs a message with the debug style.
func (c *ColorLog) Debugf(format string, args ...any) {
	c.log(LogLevelDebug, fmt.Sprintf(format, args...))
}

// WithMask adds a substring that is replaced with asterisks in every message.
// Empty masks are ignored.
func (c *ColorLog) WithMask(mask string) *ColorLog {
	if mask == "" {
		return c
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, existing := range c.masks {
		if existing == mask {
			return c
		}
	}
	c.masks = append(c.masks, mask)
	sort.Slice(c.masks, func(i, j int) bool {
		return len(c.masks[i]) > len(c.masks[j])
	})
	return c
}

// log writes a message if level passes the configured filter.
// LogLevelFatal is never filtered out.
func (c *ColorLog) log(level LogLevel, text string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if level < c.cfg.LogLevel {
		return
	}
	c.writeLocked(text, c.cfg.style(level))
}

// style returns the ANSI prefix for the given level.
func (cfg *Config) style(level LogLevel) string {
	switch level {
	case LogLevelFatal:
		return cfg.Fatal
	case LogLevelError:
		return cfg.Error
	case LogLevelWarn:
		return cfg.Warn
	case LogLevelInfo:
		return cfg.Info
	default:
		return cfg.Debug
	}
}

// writeLocked formats and writes one line. c.mu must be held.
func (c *ColorLog) writeLocked(text, style string) {
	t := time.Now()
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	sb := strings.Builder{}

	if d != c.date {
		c.date = d
		sb.WriteString("\n" + c.cfg.Date)
		sb.WriteString(c.date.Format(time.DateOnly))
		sb.WriteString(TextReset + "\n")
	}

	sb.WriteString(c.cfg.Time)
	sb.WriteString(t.Format(time.TimeOnly))
	sb.WriteString(TextReset)
	sb.WriteString(style)
	sb.WriteString(" ")
	sb.WriteString(c.maskLog(text))
	sb.WriteString(TextReset)
	sb.WriteString("\n")

	c.write(c.out, sb.String(), os.Stdout)
}

// write writes text to the destination and, optionally, duplicates it to
// the standard output. c.mu must be held.
func (c *ColorLog) write(iow io.Writer, text string, dblW io.Writer) {
	_, err := iow.Write([]byte(text))
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error to write log: %v\n", err)
	}
	if c.cfg.DoubleLogInStd && iow != dblW {
		_, _ = dblW.Write([]byte(text))
	}
}

// maskLog replaces every configured mask with asterisks. c.mu must be held.
func (c *ColorLog) maskLog(text string) string {
	for _, mask := range c.masks {
		text = strings.ReplaceAll(text, mask, maskSymbols(len(mask)))
	}
	return text
}

var ms = []string{"", "*", "**", "***", "****", "**...**"}

func maskSymbols(n int) string {
	if n <= 0 {
		return ""
	}
	if n >= len(ms) {
		return ms[len(ms)-1]
	}
	return ms[n]
}
