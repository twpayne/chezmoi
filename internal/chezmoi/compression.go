package chezmoi

import (
	"bytes"
	"compress/bzip2"
	"fmt"
	"io"

	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// A CompressionFormat is a compression format.
type CompressionFormat string

// Compression formats.
const (
	CompressionFormatNone  CompressionFormat = ""
	CompressionFormatBzip2 CompressionFormat = "bzip2"
	CompressionFormatGzip  CompressionFormat = "gzip"
	CompressionFormatXz    CompressionFormat = "xz"
	CompressionFormatZstd  CompressionFormat = "zstd"
)

// decompress returns data decompressed with compressionFormat.
func decompress(compressionFormat CompressionFormat, data []byte) ([]byte, error) {
	if compressionFormat == CompressionFormatNone {
		return data, nil
	}
	r, err := newDecompressReader(compressionFormat, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	return io.ReadAll(r)
}

// newDecompressReader returns a new [io.ReadCloser] that decompresses r with
// compressionFormat. The caller must close the returned [io.ReadCloser], which
// does not close r.
func newDecompressReader(compressionFormat CompressionFormat, r io.Reader) (io.ReadCloser, error) {
	switch compressionFormat {
	case CompressionFormatNone:
		return io.NopCloser(r), nil
	case CompressionFormatBzip2:
		return io.NopCloser(bzip2.NewReader(r)), nil
	case CompressionFormatGzip:
		gzipReader, err := gzip.NewReader(r)
		if err != nil {
			return nil, err
		}
		return gzipReader, nil
	case CompressionFormatXz:
		xzReader, err := xz.NewReader(r)
		if err != nil {
			return nil, err
		}
		return io.NopCloser(xzReader), nil
	case CompressionFormatZstd:
		zstdReader, err := zstd.NewReader(r)
		if err != nil {
			return nil, err
		}
		return zstdReader.IOReadCloser(), nil
	default:
		return nil, fmt.Errorf("%s: unknown compression format", compressionFormat)
	}
}
