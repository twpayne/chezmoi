package chezmoi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/google/go-github/v72/github"
	"golang.org/x/oauth2"
)

var githubAccessTokenEnvVars = []string{
	"CHEZMOI_GITHUB_ACCESS_TOKEN",
	"CHEZMOI_GITHUB_TOKEN",
	"GITHUB_ACCESS_TOKEN",
	"GITHUB_TOKEN",
}

// NewGitHubClient returns a new github.Client configured with an access token
// and a http client, if available.
func NewGitHubClient(ctx context.Context, httpClient *http.Client) *github.Client {
	for _, key := range githubAccessTokenEnvVars {
		if accessToken := os.Getenv(key); accessToken != "" {
			httpClient = oauth2.NewClient(
				context.WithValue(ctx, oauth2.HTTPClient, httpClient),
				oauth2.StaticTokenSource(&oauth2.Token{
					AccessToken: accessToken,
				}),
			)
			break
		}
	}
	return github.NewClient(httpClient)
}

// AnnotateGitHubError annotates err if is an 401 Unauthorized and the user has
// set a GitHub access token via an environment variable as a hint.
func AnnotateGitHubError(err error) error {
	errorResponseErr, ok := errors.AsType[*github.ErrorResponse](err)
	if !ok {
		return err
	}
	if errorResponseErr.Response == nil || errorResponseErr.Response.StatusCode != http.StatusUnauthorized {
		return err
	}
	var githubAccessTokenEnvVar string
	for _, key := range githubAccessTokenEnvVars {
		if os.Getenv(key) != "" {
			githubAccessTokenEnvVar = key
			break
		}
	}
	if githubAccessTokenEnvVar == "" {
		return err
	}
	return fmt.Errorf("possibly invalid $%s: %w", githubAccessTokenEnvVar, err)
}
