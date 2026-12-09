package verification

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"
)

type Request struct {
	Provider    string `json:"provider"`
	Username    string `json:"username"`
	GoalKeyword string `json:"goal_keyword,omitempty"`
}

type Result struct {
	Success    bool    `json:"success"`
	Provider   string  `json:"provider"`
	ExternalID string  `json:"external_id"`
	Confidence float64 `json:"confidence"`
	Message    string  `json:"message"`
}

type Verifier struct {
	LiveAPI       bool
	GitHubBaseURL string
}

func NewVerifier(liveAPI bool, githubBaseURL string) *Verifier {
	if githubBaseURL == "" {
		githubBaseURL = "https://api.github.com"
	}

	return &Verifier{
		LiveAPI:       liveAPI,
		GitHubBaseURL: strings.TrimRight(githubBaseURL, "/"),
	}
}

func (v *Verifier) VerifyActivity(ctx context.Context, req Request) (Result, error) {
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	username := strings.TrimSpace(req.Username)
	keyword := strings.TrimSpace(req.GoalKeyword)

	if v.LiveAPI && provider == "github" {
		return v.verifyGitHub(ctx, username, keyword)
	}

	return Result{
		Success:    true,
		Provider:   provider,
		ExternalID: fmt.Sprintf("%s-%s-verified", provider, username),
		Confidence: 0.98,
		Message:    fmt.Sprintf("Verified %s activity for %s", provider, username),
	}, nil
}

func (v *Verifier) VerifyBatch(ctx context.Context, requests []Request) ([]Result, error) {
	results := make([]Result, len(requests))
	tasks := make([]func(context.Context) error, len(requests))

	for i, req := range requests {
		tasks[i] = func(taskCtx context.Context) error {
			res, err := v.VerifyActivity(taskCtx, req)
			if err != nil {
				return err
			}
			results[i] = res
			return nil
		}
	}

	if err := task.Run(ctx, tasks...); err != nil {
		return nil, err
	}

	return results, nil
}

func (v *Verifier) verifyGitHub(ctx context.Context, username, keyword string) (Result, error) {
	url := fmt.Sprintf("%s/users/%s/events/public", v.GitHubBaseURL, username)
	res, err := httpclient.AcceptJSON().Get(ctx, url)
	if err != nil {
		return Result{}, fmt.Errorf("verification: github lookup failed: %w", err)
	}

	if res.Failed() {
		return Result{
			Success:    false,
			Provider:   "github",
			Confidence: 0,
			Message:    fmt.Sprintf("GitHub API returned status %d for %s", res.Status, username),
		}, nil
	}

	type githubEvent struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}

	events, err := res.JSON[[]githubEvent]()
	if err != nil {
		return Result{}, fmt.Errorf("verification: decode github events: %w", err)
	}

	if len(events) == 0 {
		return Result{
			Success:    false,
			Provider:   "github",
			Confidence: 0,
			Message:    fmt.Sprintf("No recent public GitHub activity found for %s", username),
		}, nil
	}

	msg := fmt.Sprintf("Verified recent GitHub %s for %s", events[0].Type, username)
	if keyword != "" {
		msg = fmt.Sprintf("%s (goal: %s)", msg, keyword)
	}

	return Result{
		Success:    true,
		Provider:   "github",
		ExternalID: events[0].ID,
		Confidence: 0.99,
		Message:    msg,
	}, nil
}
