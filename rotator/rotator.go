// Package rotator provides size- and period-based log file rotation.
package rotator

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Strategy selects when a log file is rotated.
type Strategy int

// Supported rotation strategies.
const (
	StrategyNone   Strategy = 0
	StrategySize   Strategy = 1
	StrategyPeriod Strategy = 2
)

var (
	// ErrClosed is returned after Close has been called.
	ErrClosed = errors.New("rotator: writer is closed")
	// ErrInvalidPattern is returned for a configuration that would match every
	// file in the directory.
	ErrInvalidPattern = errors.New("rotator: empty file prefix and extension")
)

// Options configures a Rotator.
type Options struct {
	Strategy    Strategy
	Size        int64
	Period      time.Duration
	FilePrefix  string
	Ext         string
	Count       int
	Dirname     string
	CheckPeriod time.Duration
}

// Rotator is a concurrent-safe io.WriteCloser that rotates its file.
//
// Rotated files are named <prefix><NN><ext>, for example log_00.log. Count is
// the total number of files that are kept, including the current one.
type Rotator struct {
	mu        sync.Mutex
	options   Options
	out       io.WriteCloser
	lastCheck time.Time
	createdAt time.Time
	filename  string
	closed    bool
}

// Write implements io.Writer. Rotation is checked at most once per
// Options.CheckPeriod.
func (r *Rotator) Write(p []byte) (n int, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return 0, ErrClosed
	}
	if err = r.ensureOpenLocked(); err != nil {
		return 0, err
	}
	if err = r.checkLocked(); err != nil {
		// A rotation failure must not lose the message: report the error but
		// still try to write it to the current file.
		if r.out == nil {
			return 0, err
		}
		n, writeErr := r.out.Write(p)
		return n, errors.Join(err, writeErr)
	}
	return r.out.Write(p)
}

// Close closes the current log file. It is safe to call Close more than once.
func (r *Rotator) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil
	}
	r.closed = true
	if r.out == nil {
		return nil
	}
	err := r.out.Close()
	r.out = nil
	return err
}

// ensureOpenLocked opens the current file or creates it if needed.
func (r *Rotator) ensureOpenLocked() error {
	if r.out != nil {
		return nil
	}
	if r.options.FilePrefix == "" && normalizeExt(r.options.Ext) == "" {
		return ErrInvalidPattern
	}
	if r.filename == "" {
		r.filename = getFilename(r.options.Dirname, r.options.FilePrefix, r.options.Ext, 0)
	}
	if r.options.Dirname != "" {
		if err := os.MkdirAll(r.options.Dirname, 0o755); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(r.filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		return err
	}
	r.out = f
	r.createdAt = time.Now()
	return nil
}

// checkLocked rotates the file when the configured strategy requires it.
func (r *Rotator) checkLocked() error {
	if r.options.Strategy == StrategyNone {
		return nil
	}
	if time.Since(r.lastCheck) < r.options.CheckPeriod {
		return nil
	}
	r.lastCheck = time.Now()

	switch r.options.Strategy {
	case StrategySize:
		stat, err := os.Stat(r.filename)
		if err != nil {
			return err
		}
		if stat.Size() > r.options.Size {
			return r.shiftLocked()
		}
	case StrategyPeriod:
		if time.Since(r.createdAt) >= r.options.Period {
			return r.shiftLocked()
		}
	}
	return nil
}

// shiftLocked closes the current file, renames the old files and opens a new
// current file. It never replaces the writer with stdout or stderr.
func (r *Rotator) shiftLocked() error {
	var closeErr error
	if r.out != nil {
		closeErr = r.out.Close()
		r.out = nil
	}

	oldName := r.filename
	next, getErr := getNext(r.options.Dirname, r.options.FilePrefix, r.options.Ext, r.options.Count)
	if next == "" {
		// Reopen the old file so that logging can continue.
		if f, openErr := os.OpenFile(oldName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666); openErr == nil {
			r.out = f
		} else {
			getErr = errors.Join(getErr, fmt.Errorf("reopen %s: %w", oldName, openErr))
		}
		return errors.Join(closeErr, getErr)
	}

	r.filename = next
	f, openErr := os.OpenFile(next, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if openErr != nil {
		return errors.Join(closeErr, getErr, openErr)
	}
	r.out = f
	r.createdAt = time.Now()
	return errors.Join(closeErr, getErr)
}
