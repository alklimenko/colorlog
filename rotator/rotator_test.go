package rotator

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenOrCreate(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	prefix := "testlog_open_or_create_"

	first := NewBuilder().WithDirname(dir).WithFilePrefix(prefix).Build()
	t.Cleanup(func() { assert.NoError(t, first.Close()) })
	_, err := first.Write([]byte("log1"))
	require.NoError(t, err)
	require.NoError(t, first.Close())

	second := NewBuilder().WithDirname(dir).WithFilePrefix(prefix).Build()
	t.Cleanup(func() { assert.NoError(t, second.Close()) })
	_, err = second.Write([]byte("log2"))
	require.NoError(t, err)
	require.NoError(t, second.Close())

	logFiles := getLogFiles(t, dir, prefix)
	require.Len(t, logFiles, 1)

	f, err := os.Open(filepath.Join(dir, logFiles[0]))
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	content, err := io.ReadAll(f)
	require.NoError(t, err)
	assert.Equal(t, "log1log2", string(content))
}

func TestRotatorStrategySize(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	prefix := "testlog_size_"

	r := NewBuilder().
		WithDirname(dir).
		WithStrategy(StrategySize).
		WithCount(3).
		WithSize(125).
		WithFilePrefix(prefix).
		WithCheckPeriod(0).
		Build()
	t.Cleanup(func() { assert.NoError(t, r.Close()) })

	const (
		goroutines = 10
		writes     = 1000
	)

	errCh := make(chan error, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			var err error
			for i := 0; i < writes; i++ {
				if _, e := fmt.Fprintf(r, "%d\n", i); e != nil {
					err = errors.Join(err, e)
				}
			}
			errCh <- err
		}()
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		require.NoError(t, err)
	}

	logFiles := getLogFiles(t, dir, prefix)
	require.Len(t, logFiles, 3)
	assert.Equal(t, []string{prefix + "00.log", prefix + "01.log", prefix + "02.log"}, logFiles)
}

func TestRotatorStrategyPeriod(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	prefix := "testlog_time_"

	// A negative period forces rotation on every check, which makes the test
	// independent of filesystem timestamp resolution and wall-clock timing.
	r := NewBuilder().
		WithDirname(dir).
		WithStrategy(StrategyPeriod).
		WithCount(10).
		WithPeriod(-time.Second).
		WithFilePrefix(prefix).
		WithCheckPeriod(0).
		Build()
	t.Cleanup(func() { assert.NoError(t, r.Close()) })

	const (
		goroutines = 5
		writes     = 10
	)

	errCh := make(chan error, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			var err error
			for i := 0; i < writes; i++ {
				if _, e := fmt.Fprintf(r, "%d\n", i); e != nil {
					err = errors.Join(err, e)
				}
			}
			errCh <- err
		}()
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		require.NoError(t, err)
	}

	logFiles := getLogFiles(t, dir, prefix)
	require.Len(t, logFiles, 10)

	expected := make([]string, 0, 10)
	for i := 0; i < 10; i++ {
		expected = append(expected, fmt.Sprintf("%s%02d.log", prefix, i))
	}
	assert.Equal(t, expected, logFiles)
}

func TestRotatorCreatesDir(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "nested", "logs")
	r := NewBuilder().WithDirname(dir).Build()
	t.Cleanup(func() { assert.NoError(t, r.Close()) })

	_, err := r.Write([]byte("message"))
	require.NoError(t, err)

	_, err = os.Stat(filepath.Join(dir, "log_00.log"))
	require.NoError(t, err)
}

func TestRotatorClose(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	r := NewBuilder().WithDirname(dir).Build()

	_, err := r.Write([]byte("before close"))
	require.NoError(t, err)

	require.NoError(t, r.Close())
	_, err = r.Write([]byte("after close"))
	require.ErrorIs(t, err, ErrClosed)

	// Close is idempotent.
	require.NoError(t, r.Close())
}

func TestZeroValueRotator(t *testing.T) {
	t.Parallel()

	var r Rotator
	_, err := r.Write([]byte("message"))
	require.ErrorIs(t, err, ErrInvalidPattern)
}

func TestRotatorEmptyDirname(t *testing.T) {
	t.Chdir(t.TempDir())

	r := NewBuilder().
		WithDirname("").
		WithStrategy(StrategySize).
		WithSize(1).
		WithCheckPeriod(0).
		Build()
	defer func() { assert.NoError(t, r.Close()) }()

	for i := 0; i < 3; i++ {
		_, err := r.Write([]byte("message"))
		require.NoError(t, err)
	}

	assert.Equal(t, []string{"log_00.log", "log_01.log", "log_02.log"}, getLogFiles(t, ".", "log_"))
}

func TestGetNextCountZero(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	prefix := "testlog_zero_"
	ext := ".log"

	for i := 0; i < 3; i++ {
		f, err := os.Create(getFilename(dir, prefix, ext, i))
		require.NoError(t, err)
		require.NoError(t, f.Close())
	}

	_, err := getNext(dir, prefix, ext, 0)
	require.NoError(t, err)

	assert.Empty(t, getLogFiles(t, dir, prefix))
}

func getLogFiles(t *testing.T, dir, prefix string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasPrefix(name, prefix) {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	return files
}
