package chezmoi

import (
	"runtime"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestNewUntrustedRelPath(t *testing.T) {
	expectError := EmptyRelPath
	for relPath, expected := range map[string]RelPath{
		"":                                  expectError,
		".":                                 DotRelPath,
		"..":                                expectError,
		"../alpha":                          expectError,
		"/":                                 expectError,
		"/alpha":                            expectError,
		"alpha":                             NewRelPath("alpha"),
		"alpha/":                            NewRelPath("alpha"),
		"alpha/..":                          DotRelPath,
		"alpha\x00":                         expectError,
		"alpha/beta":                        NewRelPath("alpha/beta"),
		"alpha/../beta":                     NewRelPath("beta"),
		"alpha//beta":                       NewRelPath("alpha/beta"),
		"c:file.txt":                        unixOrWindows(NewRelPath("c:file.txt"), expectError),
		`alpha\beta`:                        unixOrWindows(NewRelPath(`alpha\beta`), NewRelPath("alpha/beta")),
		`\\host\share`:                      unixOrWindows(NewRelPath(`\\host\share`), expectError),
		`C:\Windows\System32\cmd.exe`:       unixOrWindows(NewRelPath(`C:\Windows\System32\cmd.exe`), expectError),
		`\Windows\System32`:                 unixOrWindows(NewRelPath(`\Windows\System32`), expectError),
		`\\attacker.example\share\file`:     unixOrWindows(NewRelPath(`\\attacker.example\share\file`), expectError),
		"//attacker.example/share/file":     expectError,
		`\\?\C:\base\..\..\Windows\win.ini`: unixOrWindows(NewRelPath(`\\?\C:\base\..\..\Windows\win.ini`), expectError),
		`\\.\PHYSICALDRIVE0`:                unixOrWindows(NewRelPath(`\\.\PHYSICALDRIVE0`), expectError),
		`\\.\COM1`:                          unixOrWindows(NewRelPath(`\\.\COM1`), expectError),
		`\??\C:\Windows\System32`:           unixOrWindows(NewRelPath(`\??\C:\Windows\System32`), expectError),
		`\Device\HarddiskVolume3\...`:       unixOrWindows(NewRelPath(`\Device\HarddiskVolume3\...`), expectError),
		"COM1":                              unixOrWindows(NewRelPath("COM1"), expectError),
		"C:CON":                             unixOrWindows(NewRelPath("C:CON"), expectError),
	} {
		t.Run(relPath, func(t *testing.T) {
			actual, err := NewUntrustedRelPath(relPath)
			if expected == expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, expected, actual)
			}
		})
	}
}

func TestRelPathDirPrefix(t *testing.T) {
	for _, tc := range []struct {
		name        string
		relPath     RelPath
		dirPrefix   RelPath
		expected    RelPath
		expectedErr bool
	}{
		{
			name:      "child",
			relPath:   NewRelPath("dir/file"),
			dirPrefix: NewRelPath("dir"),
			expected:  NewRelPath("file"),
		},
		{
			name:      "grandchild",
			relPath:   NewRelPath("dir/subdir/file"),
			dirPrefix: NewRelPath("dir"),
			expected:  NewRelPath("subdir/file"),
		},
		{
			name:        "equal",
			relPath:     NewRelPath("dir"),
			dirPrefix:   NewRelPath("dir"),
			expectedErr: true,
		},
		{
			name:        "empty_prefix",
			relPath:     NewRelPath("dir/file"),
			dirPrefix:   EmptyRelPath,
			expectedErr: true,
		},
		{
			name:        "partial_component",
			relPath:     NewRelPath("directory/file"),
			dirPrefix:   NewRelPath("dir"),
			expectedErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, !tc.expectedErr, tc.relPath.HasDirPrefix(tc.dirPrefix))
			actual, err := tc.relPath.TrimDirPrefix(tc.dirPrefix)
			if tc.expectedErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestRelPathJoin(t *testing.T) {
	for _, tc := range []struct {
		name     string
		relPath  RelPath
		elem     string
		expected RelPath
	}{
		{
			name:     "both_empty",
			expected: EmptyRelPath,
		},
		{
			name:     "empty_base",
			elem:     "file",
			expected: NewRelPath("file"),
		},
		{
			name:     "empty_elem",
			relPath:  NewRelPath("dir"),
			expected: NewRelPath("dir"),
		},
		{
			name:     "dir_and_file",
			relPath:  NewRelPath("dir"),
			elem:     "file",
			expected: NewRelPath("dir/file"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.relPath.Join(NewRelPath(tc.elem)))
			assert.Equal(t, tc.expected, tc.relPath.JoinString(tc.elem))
		})
	}
}

func TestRelPathSplit(t *testing.T) {
	for _, tc := range []struct {
		name         string
		relPath      RelPath
		expectedDir  RelPath
		expectedFile RelPath
	}{
		{
			name:         "empty",
			relPath:      EmptyRelPath,
			expectedDir:  EmptyRelPath,
			expectedFile: EmptyRelPath,
		},
		{
			name:         "file",
			relPath:      NewRelPath("file"),
			expectedDir:  EmptyRelPath,
			expectedFile: NewRelPath("file"),
		},
		{
			name:         "file_in_dir",
			relPath:      NewRelPath("dir/subdir/file"),
			expectedDir:  NewRelPath("dir/subdir/"),
			expectedFile: NewRelPath("file"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actualDir, actualFile := tc.relPath.Split()
			assert.Equal(t, tc.expectedDir, actualDir)
			assert.Equal(t, tc.expectedFile, actualFile)
		})
	}
}

func unixOrWindows[T any](unix, windows T) T {
	if runtime.GOOS == "windows" {
		return windows
	}
	return unix
}
