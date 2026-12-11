package rotator

import (
	"os"
	"time"
)

const (
	defaultPrefix      = "log_"
	defaultExt         = ".log"
	defaultCheckPeriod = time.Second
)

// Builder configures and creates a Rotator. The zero value is not usable;
// create one with NewBuilder.
type Builder struct {
	r Rotator
}

// NewBuilder returns a builder with default options.
func NewBuilder() *Builder {
	wd, err := os.Getwd()
	if err != nil {
		// A failure to determine the working directory must not panic in a
		// library. A relative path keeps the logger usable.
		wd = "."
	}
	return &Builder{
		r: Rotator{
			options: Options{
				Strategy:    StrategyNone,
				Size:        1 * 1024 * 1024,
				Period:      24 * time.Hour,
				FilePrefix:  defaultPrefix,
				Count:       10,
				Dirname:     wd,
				Ext:         defaultExt,
				CheckPeriod: defaultCheckPeriod,
			},
			filename: getFilename(wd, defaultPrefix, defaultExt, 0),
		},
	}
}

// WithStrategy sets the rotation strategy.
func (b *Builder) WithStrategy(strategy Strategy) *Builder {
	b.r.options.Strategy = strategy
	return b
}

// WithSize sets the maximum file size for StrategySize, in bytes.
func (b *Builder) WithSize(size int64) *Builder {
	b.r.options.Size = size
	return b
}

// WithPeriod sets the rotation period for StrategyPeriod.
func (b *Builder) WithPeriod(period time.Duration) *Builder {
	b.r.options.Period = period
	return b
}

// WithFilePrefix sets the file name prefix. The default is "log_".
func (b *Builder) WithFilePrefix(filePrefix string) *Builder {
	b.r.options.FilePrefix = filePrefix
	return b
}

// WithCount sets the total number of files to keep, including the current
// one. Values below 1 keep a single file.
func (b *Builder) WithCount(count int) *Builder {
	b.r.options.Count = count
	return b
}

// WithExt sets the file extension. A leading dot is optional. The default is
// ".log".
func (b *Builder) WithExt(ext string) *Builder {
	b.r.options.Ext = ext
	return b
}

// WithDirname sets the directory for log files. The directory is created on
// the first write if it does not exist.
func (b *Builder) WithDirname(dirname string) *Builder {
	b.r.options.Dirname = dirname
	return b
}

// WithCheckPeriod sets the minimum interval between rotation checks.
func (b *Builder) WithCheckPeriod(checkPeriod time.Duration) *Builder {
	b.r.options.CheckPeriod = checkPeriod
	return b
}

// Build returns a configured Rotator.
func (b *Builder) Build() *Rotator {
	b.r.filename = getFilename(b.r.options.Dirname, b.r.options.FilePrefix, b.r.options.Ext, 0)
	return &b.r
}
