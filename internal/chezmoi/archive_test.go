package chezmoi

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"io"
	"io/fs"
	"testing"

	"github.com/alecthomas/assert/v2"

	"chezmoi.io/chezmoi/v2/internal/archivetest"
)

func TestWalkArchive(t *testing.T) {
	nestedRoot := map[string]any{
		"dir1": map[string]any{
			"subdir1": map[string]any{
				"file1": "",
				"file2": "",
			},
			"subdir2": map[string]any{
				"file1": "",
				"file2": "",
			},
		},
		"dir2": map[string]any{
			"subdir1": map[string]any{
				"file1": "",
				"file2": "",
			},
			"subdir2": map[string]any{
				"file1": "",
				"file2": "",
			},
		},
		"file1":    "",
		"file2":    "",
		"symlink1": &archivetest.Symlink{Target: "file1"},
		"symlink2": &archivetest.Symlink{Target: "file2"},
	}
	flatRoot := map[string]any{
		"dir1/subdir1/file1": "",
		"dir1/subdir1/file2": "",
		"dir1/subdir2/file1": "",
		"dir1/subdir2/file2": "",
		"dir2/subdir1/file1": "",
		"dir2/subdir1/file2": "",
		"dir2/subdir2/file1": "",
		"dir2/subdir2/file2": "",
		"file1":              "",
		"file2":              "",
		"symlink1":           &archivetest.Symlink{Target: "file1"},
		"symlink2":           &archivetest.Symlink{Target: "file2"},
	}
	for _, tc := range []struct {
		name          string
		root          map[string]any
		dataFunc      func(map[string]any) ([]byte, error)
		archiveFormat ArchiveFormat
	}{
		{
			name:          "tar",
			root:          nestedRoot,
			dataFunc:      archivetest.NewTar,
			archiveFormat: ArchiveFormatTar,
		},
		{
			name:          "zip",
			root:          nestedRoot,
			dataFunc:      archivetest.NewZip,
			archiveFormat: ArchiveFormatZip,
		},
		{
			name:          "zip-flat",
			root:          flatRoot,
			dataFunc:      archivetest.NewZip,
			archiveFormat: ArchiveFormatZip,
		},
		{
			name:          "tar-flat",
			root:          flatRoot,
			dataFunc:      archivetest.NewTar,
			archiveFormat: ArchiveFormatTar,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.dataFunc(tc.root)
			assert.NoError(t, err)

			expectedNames := []RelPath{
				NewRelPath("dir1"),
				NewRelPath("dir1/subdir1"),
				NewRelPath("dir1/subdir1/file1"),
				NewRelPath("dir1/subdir1/file2"),
				NewRelPath("dir1/subdir2"),
				NewRelPath("dir2"),
				NewRelPath("file1"),
				NewRelPath("file2"),
				NewRelPath("symlink1"),
			}

			var actualNames []RelPath
			walkArchiveFunc := func(name RelPath, info fs.FileInfo, r io.Reader, linkname string) error {
				actualNames = append(actualNames, name)
				switch name {
				case NewRelPath("dir1/subdir2"):
					return fs.SkipDir
				case NewRelPath("dir2"):
					return fs.SkipDir
				case NewRelPath("symlink1"):
					return fs.SkipAll
				default:
					return nil
				}
			}
			assert.NoError(t, WalkArchive(data, tc.archiveFormat, walkArchiveFunc))
			assert.Equal(t, expectedNames, actualNames)
		})
	}
}

func TestWalkArchiveSkipDirOnNonDir(t *testing.T) {
	root := map[string]any{
		"file1":    "",
		"file2":    "",
		"symlink1": &archivetest.Symlink{Target: "file1"},
		"symlink2": &archivetest.Symlink{Target: "file2"},
	}
	for _, tc := range []struct {
		name          string
		dataFunc      func(map[string]any) ([]byte, error)
		archiveFormat ArchiveFormat
	}{
		{
			name:          "tar",
			dataFunc:      archivetest.NewTar,
			archiveFormat: ArchiveFormatTar,
		},
		{
			name:          "zip",
			dataFunc:      archivetest.NewZip,
			archiveFormat: ArchiveFormatZip,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.dataFunc(root)
			assert.NoError(t, err)
			var actualNames []string
			assert.NoError(t, WalkArchive(data, tc.archiveFormat, func(name RelPath, _ fs.FileInfo, _ io.Reader, _ string) error {
				actualNames = append(actualNames, name.String())
				return fs.SkipDir
			}))
			assert.Equal(t, []string{"file1", "file2", "symlink1", "symlink2"}, actualNames)
		})
	}
}

func TestWalkArchiveRar(t *testing.T) {
	type entry struct {
		relPath string
		name    string
		mode    fs.FileMode
	}
	for _, tc := range []struct {
		name     string
		entries  []rarEntry
		errs     map[string]error
		expected []entry
	}{
		{
			name: "dirs_after_contents",
			entries: []rarEntry{
				{name: "dir/subdir/file", perm: 0o644},
				{name: "dir/subdir", perm: 0o700, isDir: true},
				{name: "dir", perm: 0o750, isDir: true},
			},
			expected: []entry{
				{relPath: "dir", name: "dir", mode: fs.ModeDir | 0o750},
				{relPath: "dir/subdir", name: "subdir", mode: fs.ModeDir | 0o700},
				{relPath: "dir/subdir/file", name: "file", mode: 0o644},
			},
		},
		{
			name: "implicit_dirs",
			entries: []rarEntry{
				{name: "dir/file", perm: 0o644},
			},
			expected: []entry{
				{relPath: "dir", name: "dir", mode: fs.ModeDir | 0o777},
				{relPath: "dir/file", name: "file", mode: 0o644},
			},
		},
		{
			name: "skip_dir",
			entries: []rarEntry{
				{name: "dir1/subdir/file", perm: 0o644},
				{name: "dir1/file", perm: 0o644},
				{name: "file1", perm: 0o644},
				{name: "file2", perm: 0o644},
				{name: "dir1/subdir", perm: 0o755, isDir: true},
				{name: "dir1", perm: 0o755, isDir: true},
			},
			errs: map[string]error{
				"dir1":  fs.SkipDir,
				"file1": fs.SkipDir,
			},
			expected: []entry{
				{relPath: "dir1", name: "dir1", mode: fs.ModeDir | 0o755},
				{relPath: "file1", name: "file1", mode: 0o644},
				{relPath: "file2", name: "file2", mode: 0o644},
			},
		},
		{
			name: "skip_all",
			entries: []rarEntry{
				{name: "file1", perm: 0o644},
				{name: "file2", perm: 0o644},
			},
			errs: map[string]error{
				"file1": fs.SkipAll,
			},
			expected: []entry{
				{relPath: "file1", name: "file1", mode: 0o644},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actual []entry
			assert.NoError(t, WalkArchive(newRar(tc.entries), ArchiveFormatRar, func(name RelPath, info fs.FileInfo, _ io.Reader, _ string) error {
				actual = append(actual, entry{
					relPath: name.String(),
					name:    info.Name(),
					mode:    info.Mode(),
				})
				return tc.errs[name.String()]
			}))
			assert.Equal(t, tc.expected, actual)
		})
	}
}

// A rarEntry is a directory or an empty file in a rar archive.
type rarEntry struct {
	name  string
	perm  fs.FileMode
	isDir bool
}

// newRar returns a new RAR 5.0 archive containing entries, in order. See
// https://www.rarlab.com/technote.htm.
func newRar(entries []rarEntry) []byte {
	var buffer bytes.Buffer
	buffer.Grow(1024)
	writeUvarint := func(b *bytes.Buffer, x uint64) {
		b.Write(binary.AppendUvarint(b.AvailableBuffer(), x))
	}
	writeBlock := func(header []byte) {
		var sizeAndHeader bytes.Buffer
		writeUvarint(&sizeAndHeader, uint64(len(header)))
		sizeAndHeader.Write(header)
		checksum := crc32.ChecksumIEEE(sizeAndHeader.Bytes())
		buffer.Write(binary.LittleEndian.AppendUint32(buffer.AvailableBuffer(), checksum))
		buffer.Write(sizeAndHeader.Bytes())
	}
	buffer.Write([]byte{'R', 'a', 'r', '!', 0x1a, 0x07, 0x01, 0x00})
	writeBlock([]byte{1, 0, 0}) // Main archive header.
	for _, entry := range entries {
		var header bytes.Buffer
		header.Write([]byte{2, 0}) // File header, no header flags.
		if entry.isDir {
			header.WriteByte(1) // File flags.
		} else {
			header.WriteByte(0) // File flags.
		}
		header.WriteByte(0)                            // Unpacked size.
		writeUvarint(&header, uint64(entry.perm))      // Attributes.
		header.Write([]byte{0, 1})                     // No compression, Unix host OS.
		writeUvarint(&header, uint64(len(entry.name))) // Name length.
		header.WriteString(entry.name)
		writeBlock(header.Bytes())
	}
	writeBlock([]byte{5, 0, 0}) // End of archive header.
	return buffer.Bytes()
}
