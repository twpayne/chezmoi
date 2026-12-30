package chezmoi

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"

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
			name: "tar.bz2",
			dataFunc: func(map[string]any) ([]byte, error) {
				// Go does not include a bzip2 compressor, so use a
				// pre-compressed archive with the same entries as nestedRoot.
				return []byte{
					0x42, 0x5a, 0x68, 0x39, 0x31, 0x41, 0x59, 0x26, 0x53, 0x59, 0xca, 0xf4,
					0xba, 0xc0, 0x00, 0x02, 0x4c, 0x5f, 0x80, 0xc8, 0x80, 0x40, 0x00, 0xff,
					0x80, 0x00, 0x01, 0x08, 0x48, 0x77, 0x2f, 0x1e, 0x20, 0x08, 0x88, 0x30,
					0x01, 0x23, 0x00, 0x49, 0xaa, 0x44, 0xc0, 0x99, 0x00, 0x00, 0x00, 0x61,
					0x82, 0x60, 0x4c, 0x04, 0x34, 0x64, 0xd3, 0x00, 0xa9, 0x12, 0x14, 0x1a,
					0x69, 0x84, 0x03, 0x43, 0x09, 0xea, 0x59, 0x6a, 0x22, 0xd8, 0x14, 0xa2,
					0xd0, 0xa5, 0x30, 0x2e, 0x14, 0x44, 0x58, 0x43, 0xf0, 0x36, 0x04, 0x24,
					0xaf, 0x03, 0x15, 0x2c, 0xaa, 0xac, 0xae, 0xb5, 0xad, 0x6b, 0xf0, 0x40,
					0xd0, 0x66, 0x24, 0x40, 0xd2, 0x10, 0x32, 0x08, 0x17, 0x10, 0x31, 0x21,
					0x22, 0x04, 0x04, 0x81, 0x7d, 0xea, 0xaa, 0xaa, 0xaa, 0xaa, 0xaa, 0xb9,
					0x90, 0xac, 0x83, 0x14, 0x89, 0x19, 0x21, 0x44, 0x48, 0xe2, 0xde, 0x29,
					0xc0, 0xe2, 0xcd, 0x12, 0x34, 0x4d, 0x0a, 0x1f, 0x07, 0x2a, 0x6d, 0x63,
					0x74, 0x4b, 0xcd, 0x30, 0x2e, 0xc9, 0x91, 0x9d, 0x37, 0x65, 0x34, 0x89,
					0xe4, 0xc4, 0xc3, 0x45, 0xcc, 0x25, 0x6f, 0xc9, 0x15, 0xdf, 0x72, 0x95,
					0x54, 0x8c, 0xd4, 0xf0, 0x45, 0xb8, 0x68, 0x2c, 0x50, 0xc1, 0x23, 0xa2,
					0x1d, 0x49, 0xf4, 0xd6, 0x8d, 0x52, 0x95, 0x45, 0x27, 0x42, 0x72, 0x2f,
					0xde, 0xcb, 0xbe, 0x64, 0xc9, 0xcd, 0x13, 0xb3, 0xa9, 0x3b, 0x35, 0x5b,
					0xf9, 0x0a, 0x44, 0xda, 0x86, 0xc2, 0x6c, 0x6a, 0x92, 0x6a, 0x1c, 0xd6,
					0xe2, 0x91, 0xfe, 0x2e, 0xe4, 0x8a, 0x70, 0xa1, 0x21, 0x95, 0xe9, 0x75,
					0x80,
				}, nil
			},
			archiveFormat: ArchiveFormatTarBz2,
		},
		{
			name:          "tar.gz",
			root:          nestedRoot,
			dataFunc:      newCompressedTar(CompressionFormatGzip),
			archiveFormat: ArchiveFormatTarGz,
		},
		{
			name:          "tar.xz",
			root:          nestedRoot,
			dataFunc:      newCompressedTar(CompressionFormatXz),
			archiveFormat: ArchiveFormatTarXz,
		},
		{
			name:          "tar.zst",
			root:          nestedRoot,
			dataFunc:      newCompressedTar(CompressionFormatZstd),
			archiveFormat: ArchiveFormatTarZst,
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
			assert.NoError(
				t,
				WalkArchive(data, tc.archiveFormat, func(name RelPath, _ fs.FileInfo, _ io.Reader, _ string) error {
					actualNames = append(actualNames, name.String())
					return fs.SkipDir
				}),
			)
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
			assert.NoError(
				t,
				WalkArchive(
					newRar(tc.entries),
					ArchiveFormatRar,
					func(name RelPath, info fs.FileInfo, _ io.Reader, _ string) error {
						actual = append(actual, entry{
							relPath: name.String(),
							name:    info.Name(),
							mode:    info.Mode(),
						})
						return tc.errs[name.String()]
					},
				),
			)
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

// newCompressedTar returns a function that returns a new tar archive compressed
// with compressionFormat.
func newCompressedTar(compressionFormat CompressionFormat) func(map[string]any) ([]byte, error) {
	return func(root map[string]any) ([]byte, error) {
		data, err := archivetest.NewTar(root)
		if err != nil {
			return nil, err
		}
		return compress(compressionFormat, data)
	}
}

// compress returns data compressed with compressionFormat.
func compress(compressionFormat CompressionFormat, data []byte) ([]byte, error) {
	var (
		buffer      bytes.Buffer
		writeCloser io.WriteCloser
		err         error
	)
	switch compressionFormat {
	case CompressionFormatNone:
		return data, nil
	case CompressionFormatGzip:
		writeCloser = gzip.NewWriter(&buffer)
	case CompressionFormatXz:
		writeCloser, err = xz.NewWriter(&buffer)
	case CompressionFormatZstd:
		writeCloser, err = zstd.NewWriter(&buffer)
	default:
		return nil, fmt.Errorf("%s: unsupported compression format", compressionFormat)
	}
	if err != nil {
		return nil, err
	}
	if _, err := writeCloser.Write(data); err != nil {
		return nil, err
	}
	if err := writeCloser.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
