package chezmoi

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestSourceRelPath(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		sourceStatePath       SourceRelPath
		expectedDirPath       SourceRelPath
		expectedTargetRelPath RelPath
	}{
		{
			name:                  "dir",
			sourceStatePath:       NewSourceRelDirPath("dir"),
			expectedDirPath:       NewSourceRelDirPath("."),
			expectedTargetRelPath: NewRelPath("dir"),
		},
		{
			name:                  "exact_dir",
			sourceStatePath:       NewSourceRelDirPath("exact_dir"),
			expectedDirPath:       NewSourceRelDirPath("."),
			expectedTargetRelPath: NewRelPath("dir"),
		},
		{
			name:                  "exact_dir_private_dir",
			sourceStatePath:       NewSourceRelDirPath("exact_dir/private_dir"),
			expectedDirPath:       NewSourceRelDirPath("exact_dir"),
			expectedTargetRelPath: NewRelPath("dir/dir"),
		},
		{
			name:                  "file",
			sourceStatePath:       NewSourceRelPath("file"),
			expectedDirPath:       NewSourceRelDirPath("."),
			expectedTargetRelPath: NewRelPath("file"),
		},
		{
			name:                  "dot_file",
			sourceStatePath:       NewSourceRelPath("dot_file"),
			expectedDirPath:       NewSourceRelDirPath("."),
			expectedTargetRelPath: NewRelPath(".file"),
		},
		{
			name:                  "exact_dir_executable_file",
			sourceStatePath:       NewSourceRelPath("exact_dir/executable_file"),
			expectedDirPath:       NewSourceRelDirPath("exact_dir"),
			expectedTargetRelPath: NewRelPath("dir/file"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedDirPath, tc.sourceStatePath.Dir())
			targetRelPath, err := tc.sourceStatePath.TargetRelPath("")
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedTargetRelPath, targetRelPath)
		})
	}
}

func TestSourceRelPathIsEmpty(t *testing.T) {
	assert.True(t, emptySourceRelPath.IsEmpty())
	assert.True(t, NewSourceRelPath("").IsEmpty())
	assert.False(t, NewSourceRelDirPath("").IsEmpty())
	assert.False(t, NewSourceRelPath("file").IsEmpty())
}

func TestSourceRelPathJoin(t *testing.T) {
	for _, tc := range []struct {
		name           string
		sourceRelPath  SourceRelPath
		sourceRelPaths []SourceRelPath
		expected       SourceRelPath
	}{
		{
			name:          "none",
			sourceRelPath: NewSourceRelDirPath("dir"),
			expected:      NewSourceRelDirPath("dir"),
		},
		{
			name:           "empty_and_file",
			sourceRelPath:  emptySourceRelPath,
			sourceRelPaths: []SourceRelPath{NewSourceRelPath("file")},
			expected:       NewSourceRelPath("file"),
		},
		{
			name:           "dir_and_file",
			sourceRelPath:  NewSourceRelDirPath("dir"),
			sourceRelPaths: []SourceRelPath{NewSourceRelPath("file")},
			expected:       NewSourceRelPath("dir/file"),
		},
		{
			name:          "dir_and_dirs",
			sourceRelPath: NewSourceRelDirPath("dir"),
			sourceRelPaths: []SourceRelPath{
				NewSourceRelDirPath("subdir1"),
				NewSourceRelDirPath("subdir2"),
			},
			expected: NewSourceRelDirPath("dir/subdir1/subdir2"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.sourceRelPath.Join(tc.sourceRelPaths...))
		})
	}
}

func TestSourceRelPathSplit(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		sourceRelPath            SourceRelPath
		expectedDir              SourceRelPath
		expectedFile             SourceRelPath
		expectedDirTargetRelPath RelPath
	}{
		{
			name:                     "file",
			sourceRelPath:            NewSourceRelPath("dot_file"),
			expectedDir:              NewSourceRelDirPath(""),
			expectedFile:             NewSourceRelPath("dot_file"),
			expectedDirTargetRelPath: DotRelPath,
		},
		{
			name:                     "file_in_dir",
			sourceRelPath:            NewSourceRelPath("exact_dir/private_subdir/dot_file"),
			expectedDir:              NewSourceRelDirPath("exact_dir/private_subdir/"),
			expectedFile:             NewSourceRelPath("dot_file"),
			expectedDirTargetRelPath: NewRelPath("dir/subdir"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actualDir, actualFile := tc.sourceRelPath.Split()
			assert.Equal(t, tc.expectedDir, actualDir)
			assert.Equal(t, tc.expectedFile, actualFile)

			// Calling Dir on the directory must only remove the trailing slash.
			actualDirTargetRelPath, err := actualDir.Dir().TargetRelPath("")
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedDirTargetRelPath, actualDirTargetRelPath)
		})
	}
}

func TestSourceRelPathTargetRelPathEncryptedSuffix(t *testing.T) {
	actual, err := NewSourceRelPath("exact_dir/encrypted_dot_file.age").TargetRelPath(".age")
	assert.NoError(t, err)
	assert.Equal(t, NewRelPath("dir/.file"), actual)
}

func TestSourceRelPathTargetRelPathErrors(t *testing.T) {
	for _, tc := range []struct {
		name          string
		sourceRelPath SourceRelPath
	}{
		{
			name:          "dir_with_trailing_slash",
			sourceRelPath: NewSourceRelDirPath("dir/"),
		},
		{
			name:          "dir_with_only_attributes",
			sourceRelPath: NewSourceRelDirPath("exact_"),
		},
		{
			name:          "invalid_parent_dir",
			sourceRelPath: NewSourceRelPath("exact_/file"),
		},
		{
			name:          "empty_file_name",
			sourceRelPath: NewSourceRelPath("dir/"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.sourceRelPath.TargetRelPath("")
			assert.Error(t, err)
		})
	}
}
