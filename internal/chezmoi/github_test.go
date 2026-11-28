package chezmoi

import (
	"net/http"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestAnnotateGitHubError(t *testing.T) {
	ctx := t.Context()
	t.Setenv("CHEZMOI_GITHUB_ACCESS_TOKEN", "invalid")
	client := NewGitHubClient(ctx, http.DefaultClient)
	_, _, err := client.Repositories.GetLatestRelease(ctx, "twpayne", "chezmoi")
	assert.Error(t, err)
	err = AnnotateGitHubError(err)
	assert.Contains(t, err.Error(), "possibly invalid $CHEZMOI_GITHUB_ACCESS_TOKEN: ")
}
