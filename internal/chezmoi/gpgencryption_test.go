package chezmoi

import (
	"runtime"
	"testing"

	"github.com/alecthomas/assert/v2"

	"chezmoi.io/chezmoi/v2/internal/chezmoitest"
)

func TestGPGEncryption(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping gpg tests on Windows")
	}
	command := lookPathOrSkip(t, "gpg")

	tempDir := t.TempDir()
	key, passphrase, err := chezmoitest.GPGGenerateKey(command, tempDir)
	assert.NoError(t, err)

	for _, tc := range []struct {
		name       string
		recipient  string
		recipients []string
		symmetric  bool
		suffix     string
	}{
		{
			name:      "asymmetric",
			recipient: key,
		},
		{
			name:       "asymmetric_recipients",
			recipients: []string{key},
		},
		{
			name:      "asymmetric_suffix",
			recipient: key,
			suffix:    ".asc",
		},
		{
			name:      "symmetric",
			symmetric: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testEncryption(t, &GPGEncryption{
				Command: command,
				Args: []string{
					"--homedir", tempDir,
					"--no-tty",
					"--passphrase", passphrase,
					"--pinentry-mode", "loopback",
				},
				Recipient:  tc.recipient,
				Recipients: tc.recipients,
				Symmetric:  tc.symmetric,
				Suffix:     tc.suffix,
			})
		})
	}
}

func TestGPGEncryptionEncryptArgsRecipients(t *testing.T) {
	e := &GPGEncryption{
		Recipient:  "recipient1",
		Recipients: []string{"recipient2", "recipient3"},
	}
	assert.Equal(t, []string{
		"--armor",
		"--output", "/ciphertext",
		"--recipient", "recipient1",
		"--recipient", "recipient2",
		"--recipient", "recipient3",
		"--encrypt",
		"/plaintext",
	}, e.encryptArgs(NewAbsPath("/plaintext"), NewAbsPath("/ciphertext")))
}
