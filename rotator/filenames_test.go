package rotator

import (
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_GetNext(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	prefix := "log_getnext_"
	ext := ".txt"

	// unique, non ordered rand ints
	nums := make([]int, 10)
	for i := range nums {
		nums[i] = rand.Intn(100)*10 + i
	}

	for _, num := range nums {
		file, err := os.Create(getFilename(dir, prefix, ext, num))
		require.NoError(t, err)
		require.NoError(t, file.Close())
	}

	fn := filepath.Join(dir, prefix+"00"+ext)
	for range 7 {
		f, err := getNext(dir, prefix, ext, 3)
		require.NoError(t, err)
		assert.Equal(t, fn, f)
	}

	files := getLogFiles(t, dir, prefix)
	assert.Len(t, files, 2)
	assert.Equal(t, []string{prefix + "01" + ext, prefix + "02" + ext}, files)
}

func Test_GetNext_SparseNames(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	prefix := "log_sparse_"
	ext := ".log"

	// Sparse names used to overwrite each other while shifting.
	for _, num := range []int{2, 3} {
		file, err := os.Create(getFilename(dir, prefix, ext, num))
		require.NoError(t, err)
		_, err = file.WriteString(strconv.Itoa(num))
		require.NoError(t, err)
		require.NoError(t, file.Close())
	}

	_, err := getNext(dir, prefix, ext, 5)
	require.NoError(t, err)

	assert.Equal(t, []string{prefix + "01" + ext, prefix + "02" + ext}, getLogFiles(t, dir, prefix))

	content, err := os.ReadFile(filepath.Join(dir, prefix+"01"+ext))
	require.NoError(t, err)
	assert.Equal(t, "2", string(content))

	content, err = os.ReadFile(filepath.Join(dir, prefix+"02"+ext))
	require.NoError(t, err)
	assert.Equal(t, "3", string(content))
}

func Test_GetNext_IgnoresNonCanonicalNames(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	prefix := "log_canonical_"
	ext := ".log"

	canonical, err := os.Create(getFilename(dir, prefix, ext, 0))
	require.NoError(t, err)
	require.NoError(t, canonical.Close())

	foreign := filepath.Join(dir, prefix+"1"+ext)
	file, err := os.Create(foreign)
	require.NoError(t, err)
	require.NoError(t, file.Close())

	_, err = getNext(dir, prefix, ext, 5)
	require.NoError(t, err)

	_, err = os.Stat(foreign)
	require.NoError(t, err, "non-canonical file must not be touched")
	require.FileExists(t, filepath.Join(dir, prefix+"01"+ext))
}

func Test_GetNext_InvalidPattern(t *testing.T) {
	t.Parallel()

	_, err := getNext(t.TempDir(), "", "", 5)
	require.ErrorIs(t, err, ErrInvalidPattern)
}

func Test_getFilename(t *testing.T) {
	t.Parallel()

	filename := getFilename("aaa", "log_getfilename_", ".logfile", 14)
	assert.Equal(t, "aaa/log_getfilename_14.logfile", filename)

	filename = getFilename("aaa", "log_getfilename_", "log", 14)
	assert.Equal(t, "aaa/log_getfilename_14.log", filename)
}
