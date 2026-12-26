package chezmoi

import (
	"io/fs"
	"os"
	"runtime"
	"testing"

	"github.com/alecthomas/assert/v2"
)

var _ Encryption = TransparentEncryption{}

func TestTransparentEncryptionDecryptToFile(t *testing.T) {
	expectedPlaintext := []byte("plaintext\n")
	plaintextAbsPath := NewAbsPath(t.TempDir()).JoinString("plaintext")

	assert.NoError(t, TransparentEncryption{}.DecryptToFile(plaintextAbsPath, expectedPlaintext))

	actualPlaintext, err := os.ReadFile(plaintextAbsPath.String())
	assert.NoError(t, err)
	assert.Equal(t, expectedPlaintext, actualPlaintext)

	if runtime.GOOS != "windows" {
		fileInfo, err := os.Stat(plaintextAbsPath.String())
		assert.NoError(t, err)
		assert.Equal(t, fs.FileMode(0o600), fileInfo.Mode().Perm())
	}
}
