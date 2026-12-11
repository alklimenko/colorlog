package rotator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// getNext removes old files, shifts the remaining ones and returns the name
// for the new current file. count is the total number of files to keep,
// including the new one.
func getNext(dirName, namePrefix, ext string, count int) (string, error) {
	if dirName == "" {
		dirName = "."
	}
	ext = normalizeExt(ext)
	if namePrefix == "" && ext == "" {
		return "", ErrInvalidPattern
	}

	logfilesMap, err := listLogFiles(dirName, namePrefix, ext)
	if err != nil {
		return "", err
	}

	keys := make([]int, 0, len(logfilesMap))
	for k := range logfilesMap {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	keep := count - 1
	if keep < 0 {
		keep = 0
	}
	if keep > len(keys) {
		keep = len(keys)
	}

	var errs []error

	// Remove the files above the retention limit.
	for i := len(keys) - 1; i >= keep; i-- {
		name := filepath.Join(dirName, logfilesMap[keys[i]])
		if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("remove %s: %w", name, err))
		}
	}

	// Shift the remaining files to positions 1..keep. The move goes through
	// temporary names so that sparse or non-contiguous names cannot overwrite
	// each other.
	type move struct {
		from string
		to   string
	}
	moves := make([]move, 0, keep)
	for i := keep - 1; i >= 0; i-- {
		from := filepath.Join(dirName, logfilesMap[keys[i]])
		tmp := tempName(dirName, namePrefix, ext, keys[i])
		if err := os.Rename(from, tmp); err != nil {
			if !os.IsNotExist(err) {
				errs = append(errs, fmt.Errorf("rename %s: %w", from, err))
			}
			continue
		}
		moves = append(moves, move{from: tmp, to: getFilename(dirName, namePrefix, ext, i+1)})
	}
	for _, m := range moves {
		if err := os.Rename(m.from, m.to); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("rename %s: %w", m.from, err))
		}
	}

	return getFilename(dirName, namePrefix, ext, 0), errors.Join(errs...)
}

// listLogFiles returns canonical rotated files found in dirName, indexed by
// their number. Non-canonical names are ignored so that foreign files are
// never deleted or renamed.
func listLogFiles(dirName, namePrefix, ext string) (map[int]string, error) {
	entries, err := os.ReadDir(dirName)
	if err != nil {
		return nil, err
	}

	logfilesMap := make(map[int]string, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, namePrefix) || !strings.HasSuffix(name, ext) {
			continue
		}

		numStr := strings.TrimSuffix(strings.TrimPrefix(name, namePrefix), ext)
		num, err := strconv.Atoi(numStr)
		if err != nil || num < 0 {
			continue
		}
		if filepath.Base(getFilename("", namePrefix, ext, num)) != name {
			continue
		}
		logfilesMap[num] = name
	}
	return logfilesMap, nil
}

func tempName(dirName, namePrefix, ext string, num int) string {
	return filepath.Join(dirName, fmt.Sprintf("%s.tmp-%d%s", namePrefix, num, ext))
}

func normalizeExt(ext string) string {
	if ext == "" || strings.HasPrefix(ext, ".") {
		return ext
	}
	return "." + ext
}

func getFilename(dirName, namePrefix, ext string, num int) string {
	return filepath.Join(dirName, fmt.Sprintf("%s%02d%s", namePrefix, num, normalizeExt(ext)))
}
