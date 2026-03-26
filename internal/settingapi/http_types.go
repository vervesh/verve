package settingapi

import (
	"regexp"

	"github.com/cohesivestack/valgo"

	"github.com/vervesh/verve/internal/githubtoken"
)

var queueNameRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$|^[a-z0-9]$`)

func isValidQueueName(s string) bool {
	return queueNameRegex.MatchString(s)
}

// SaveGitHubTokenRequest is the request body for saving a GitHub token.
type SaveGitHubTokenRequest struct {
	Token string `json:"token"`
}

func (r SaveGitHubTokenRequest) Validate() error {
	return valgo.Is(
		valgo.String(r.Token, "token").Not().Blank().Passing(
			githubtoken.IsValidTokenPrefix,
			"Must be a GitHub personal access token starting with ghp_ or github_pat_",
		),
	).ToError()
}

// GitHubTokenStatusResponse indicates whether a GitHub token is configured.
type GitHubTokenStatusResponse struct {
	Configured  bool `json:"configured"`
	FineGrained bool `json:"fine_grained,omitempty"`
}

// DefaultModelRequest is the request body for setting the default model.
type DefaultModelRequest struct {
	Model string `json:"model"`
}

func (r DefaultModelRequest) Validate() error {
	return valgo.Is(valgo.String(r.Model, "model").Not().Blank()).ToError()
}

// DefaultModelResponse is the response for getting the default model.
type DefaultModelResponse struct {
	Model      string `json:"model"`
	Configured bool   `json:"configured"`
}

// WorkerQueueRequest is the request body for adding a worker queue.
type WorkerQueueRequest struct {
	Name string `json:"name"`
}

func (r WorkerQueueRequest) Validate() error {
	return valgo.Is(
		valgo.String(r.Name, "name").Not().Blank().Passing(
			isValidQueueName,
			"Must contain only lowercase letters, numbers, and hyphens",
		),
	).ToError()
}

// RemoveWorkerQueueRequest captures the queue name path parameter.
type RemoveWorkerQueueRequest struct {
	Name string `param:"name" json:"-"`
}

func (r RemoveWorkerQueueRequest) Validate() error {
	return valgo.Is(valgo.String(r.Name, "name").Not().Blank()).ToError()
}
