package chezmoi

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/alecthomas/assert/v2"

	"chezmoi.io/chezmoi/v2/internal/chezmoitest"
)

func TestNewAbsPathFromExtPath(t *testing.T) {
	wd, err := os.Getwd()
	assert.NoError(t, err)
	wdAbsPath := NewAbsPath(wd)
	homeDirAbsPath, err := NormalizePath(chezmoitest.HomeDir())
	assert.NoError(t, err)

	for _, tc := range []struct {
		name     string
		extPath  string
		expected AbsPath
	}{
		{
			name:     "empty",
			expected: wdAbsPath,
		},
		{
			name:     "file",
			extPath:  "file",
			expected: wdAbsPath.JoinString("file"),
		},
		{
			name:     "tilde",
			extPath:  "~",
			expected: homeDirAbsPath,
		},
		{
			name:     "tilde_home_file",
			extPath:  "~/file",
			expected: homeDirAbsPath.JoinString("file"),
		},
		{
			name:     "tilde_home_file_windows",
			extPath:  `~\file`,
			expected: homeDirAbsPath.JoinString("file"),
		},
		{
			name:     "tilde_slash",
			extPath:  "~/",
			expected: homeDirAbsPath,
		},
		{
			name:     "tilde_parent",
			extPath:  "~/..",
			expected: homeDirAbsPath.Dir(),
		},
		{
			name:     "tilde_parent_file",
			extPath:  "~/../other/file",
			expected: homeDirAbsPath.Dir().JoinString("other/file"),
		},
		{
			name:     "tilde_parent_file_windows",
			extPath:  `~\..\other\file`, //nolint:misspell
			expected: homeDirAbsPath.Dir().JoinString("other/file"),
		},
		{
			name:     "dot_tilde",
			extPath:  "./~",
			expected: wdAbsPath.JoinString("~"),
		},
		{
			name:     "abs_unclean",
			extPath:  homeDirAbsPath.String() + "/dir/../file",
			expected: homeDirAbsPath.JoinString("file"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chezmoitest.SkipUnlessGOOS(t, tc.name)

			actual, err := NewAbsPathFromExtPath(tc.extPath, homeDirAbsPath)
			assert.NoError(t, err)
			assert.Equal(t, filepath.ToSlash(filepath.Clean(actual.String())), actual.String())
			normalizedActual, err := NormalizePath(actual.String())
			assert.NoError(t, err)
			expected, err := NormalizePath(tc.expected.String())
			assert.NoError(t, err)
			assert.Equal(t, expected, normalizedActual)
		})
	}
}

func TestAbsPathJoin(t *testing.T) {
	for i, tc := range []struct {
		skip     bool
		absPath  AbsPath
		relPath  RelPath
		expected AbsPath
	}{
		{
			absPath:  NewAbsPath("/home/user"),
			relPath:  NewRelPath(".local/share/chezmoi"),
			expected: NewAbsPath("/home/user/.local/share/chezmoi"),
		},
		{
			absPath:  RootAbsPath,
			relPath:  NewRelPath("file"),
			expected: NewAbsPath("/file"),
		},
		{
			skip:     runtime.GOOS != "windows",
			absPath:  NewAbsPath("//WSL.LOCALHOST/UBUNTU/home/user"),
			relPath:  NewRelPath(".local/share/chezmoi"),
			expected: NewAbsPath("//WSL.LOCALHOST/UBUNTU/home/user/.local/share/chezmoi"),
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			if tc.skip {
				t.Skip()
			}
			assert.Equal(t, tc.expected, tc.absPath.Join(tc.relPath))
		})
	}
}

func TestAbsPathDirPrefix(t *testing.T) {
	for _, tc := range []struct {
		name            string
		absPath         AbsPath
		dirPrefix       AbsPath
		expectedRelPath RelPath
		expectedErr     bool
	}{
		{
			name:            "equal",
			absPath:         NewAbsPath("/home/user"),
			dirPrefix:       NewAbsPath("/home/user"),
			expectedRelPath: EmptyRelPath,
		},
		{
			name:            "child",
			absPath:         NewAbsPath("/home/user/dir/file"),
			dirPrefix:       NewAbsPath("/home/user"),
			expectedRelPath: NewRelPath("dir/file"),
		},
		{
			name:            "prefix_with_trailing_slash",
			absPath:         NewAbsPath("/home/user/file"),
			dirPrefix:       NewAbsPath("/home/user/"),
			expectedRelPath: NewRelPath("file"),
		},
		{
			name:            "equal_prefix_with_trailing_slash",
			absPath:         NewAbsPath("/home/user"),
			dirPrefix:       NewAbsPath("/home/user/"),
			expectedRelPath: EmptyRelPath,
		},
		{
			name:            "root",
			absPath:         NewAbsPath("/file"),
			dirPrefix:       RootAbsPath,
			expectedRelPath: NewRelPath("file"),
		},
		{
			name:        "partial_component",
			absPath:     NewAbsPath("/home/username"),
			dirPrefix:   NewAbsPath("/home/user"),
			expectedErr: true,
		},
		{
			name:        "parent",
			absPath:     NewAbsPath("/home"),
			dirPrefix:   NewAbsPath("/home/user"),
			expectedErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, !tc.expectedErr, tc.absPath.HasDirPrefix(tc.dirPrefix))
			actualRelPath, err := tc.absPath.TrimDirPrefix(tc.dirPrefix)
			if tc.expectedErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedRelPath, actualRelPath)
		})
	}
}

func TestAbsPathUnmarshalText(t *testing.T) {
	expected := NewAbsPath("/home/user/file")
	var actual AbsPath
	assert.NoError(t, actual.UnmarshalText([]byte(filepath.FromSlash(expected.String()))))
	assert.Equal(t, expected, actual)
}

func TestAbsPathSplit(t *testing.T) {
	for _, tc := range []struct {
		name         string
		absPath      AbsPath
		expectedDir  AbsPath
		expectedFile RelPath
	}{
		{
			name:         "root",
			absPath:      RootAbsPath,
			expectedDir:  RootAbsPath,
			expectedFile: EmptyRelPath,
		},
		{
			name:         "file_in_root",
			absPath:      NewAbsPath("/file"),
			expectedDir:  RootAbsPath,
			expectedFile: NewRelPath("file"),
		},
		{
			name:         "file_in_dir",
			absPath:      NewAbsPath("/home/user/file"),
			expectedDir:  NewAbsPath("/home/user"),
			expectedFile: NewRelPath("file"),
		},
		{
			name:         "file_in_drive_root_windows",
			absPath:      NewAbsPath("C:/file"),
			expectedDir:  NewAbsPath("C:/"),
			expectedFile: NewRelPath("file"),
		},
		{
			name:         "file_in_drive_dir_windows",
			absPath:      NewAbsPath("C:/dir/file"),
			expectedDir:  NewAbsPath("C:/dir"),
			expectedFile: NewRelPath("file"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chezmoitest.SkipUnlessGOOS(t, tc.name)

			actualDir, actualFile := tc.absPath.Split()
			assert.Equal(t, tc.expectedDir, actualDir)
			assert.Equal(t, tc.expectedFile, actualFile)
		})
	}
}
