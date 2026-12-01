// Copyright © 2024 Pradeep Kumar Balakrishnan <pradeep.devlabs@gmail.com>
// SPDX-License-Identifier: MIT

package processor

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pradyb/sgh-cli/internal/async"
	"github.com/pradyb/sgh-cli/internal/model"
	"github.com/pradyb/sgh-cli/pkg/context"
	"github.com/pradyb/sgh-cli/pkg/logger"
	"github.com/pradyb/sgh-cli/pkg/repo"
	"github.com/pradyb/sgh-cli/pkg/ui"
)

type OperationEnum int

const (
	OperationCreateBranch OperationEnum = iota
	OperationDeleteBranch
	OperationCreateTag
	OperationDeleteTag
	OperationCreatePullRequest
	OperationListPullRequest
	OperationUpdatePullRequest
	OperationReviewPullRequest
	OperationMergePullRequest
	OperationListProtectedBranch
	OperationUpdateProtectedBranch
	OperationDeleteProtectedBranch
	OperationPostRelease
	OperationListCommits
	OperationListWorkflowRuns
	OperationRerunWorkflow
	OperationCancelWorkflow
	OperationListBranches
	OperationListTags
	OperationListSecretScanningAlerts
	OperationListIssues
)

var RepoOperationConfig = map[OperationEnum]map[string]string{
	OperationCreateBranch: {
		"message": "Creating Branch",
	},
	OperationDeleteBranch: {
		"message": "Deleting Branch",
	},
	OperationCreateTag: {
		"message": "Creating Tag",
	},
	OperationDeleteTag: {
		"message": "Deleting Tag",
	},
	OperationCreatePullRequest: {
		"message": "Creating Pull Request",
	},
	OperationListPullRequest: {
		"message": "Listing Pull Requests",
	},
	OperationUpdatePullRequest: {
		"message": "Updating Pull Request",
	},
	OperationReviewPullRequest: {
		"message": "Reviewing Pull Request",
	},
	OperationMergePullRequest: {
		"message": "Merging Pull Request",
	},
	OperationListProtectedBranch: {
		"message": "Listing Protected Branch",
	},
	OperationUpdateProtectedBranch: {
		"message": "Updating Protected Branch",
	},
	OperationDeleteProtectedBranch: {
		"message": "Deleting Protected Branch",
	},
	OperationPostRelease: {
		"message": "Post Release",
	},
	OperationListCommits: {
		"message": "Listing Commits",
	},
	OperationListWorkflowRuns: {
		"message": "Listing Workflow Runs",
	},
	OperationRerunWorkflow: {
		"message": "Rerunning Workflow",
	},
	OperationCancelWorkflow: {
		"message": "Cancelling Workflow",
	},
	OperationListBranches: {
		"message": "Listing Branches",
	},
	OperationListTags: {
		"message": "Listing Tags",
	},
	OperationListSecretScanningAlerts: {
		"message": "Listing Secret Scanning Alerts",
	},
	OperationListIssues: {
		"message": "Listing Issues",
	},
}

type OperationResultType interface {
	bool | model.DispatchRun | model.RefResponse | model.PullRequestResponse | []model.PullRequestResponse | model.ProtectedBranch | []model.ProtectedBranch | model.PostReleaseResponse | []model.PostReleaseResponse | model.CommitResponse | []model.CommitResponse | model.ReviewPullRequestResponse | []model.ReviewPullRequestResponse | model.MergeResponse | []model.MergeResponse | []model.WorkflowRun | []model.BranchResponse | []model.TagResponse | []model.SecretScanningAlert | []model.IssueResponse
}

type RepoOperationResult[R OperationResultType] struct {
	OperationType string
	Result        R
}

type (
	RepoOperationHandler[R OperationResultType]       func(ctx *context.Context, orgName, repoName string) (R, error)
	RepoOperationResultHandler[R OperationResultType] func(repoName string, result RepoOperationResult[R])
	RepoOperationErrorHandler                         func(repoName string, err error)
)

type BranchOperationData struct {
	NewBranchName string
	RefBranchName string
}

// String returns a string representation of the operation enum
func (o OperationEnum) String() string {
	switch o {
	case OperationCreateBranch:
		return "CreateBranch"
	case OperationDeleteBranch:
		return "DeleteBranch"
	case OperationCreateTag:
		return "CreateTag"
	case OperationDeleteTag:
		return "DeleteTag"
	case OperationCreatePullRequest:
		return "CreatePullRequest"
	case OperationListPullRequest:
		return "ListPullRequest"
	case OperationUpdatePullRequest:
		return "UpdatePullRequest"
	case OperationReviewPullRequest:
		return "ReviewPullRequest"
	case OperationMergePullRequest:
		return "MergePullRequest"
	case OperationListProtectedBranch:
		return "ListProtectedBranch"
	case OperationUpdateProtectedBranch:
		return "UpdateProtectedBranch"
	case OperationDeleteProtectedBranch:
		return "DeleteProtectedBranch"
	case OperationPostRelease:
		return "PostRelease"
	case OperationListCommits:
		return "ListCommits"
	case OperationListWorkflowRuns:
		return "ListWorkflowRuns"
	case OperationRerunWorkflow:
		return "RerunWorkflow"
	case OperationCancelWorkflow:
		return "CancelWorkflow"
	case OperationListBranches:
		return "ListBranches"
	case OperationListTags:
		return "ListTags"
	case OperationListSecretScanningAlerts:
		return "ListSecretScanningAlerts"
	case OperationListIssues:
		return "ListIssues"
	default:
		return fmt.Sprintf("UnknownOperation(%d)", o)
	}
}

// UseOrgSearch reports whether a list command may answer with its single GraphQL search
// (org:<name>, or repo:<org>/<name> for exactly one -r) instead of going repo by repo.
// An org-wide search cannot apply the configured include/exclude patterns or --exclude-repo,
// so with no -r it is only used when neither is in play; otherwise the caller must take the
// per-repo path, which resolves the selected repos like `repo list` and `workflow list` do.
func UseOrgSearch(ctx *context.Context, orgName string, repos, excludeRepos []string) bool {
	if len(repos) == 1 {
		return true
	}
	return len(repos) == 0 && len(excludeRepos) == 0 &&
		len(ctx.Config.IncludePatterns(orgName)) == 0 && len(ctx.Config.ExcludePatterns(orgName)) == 0
}

// ResolveRepositoryNames resolves the target repositories without executing any operation.
// Used by dry-run mode to preview which repos would be affected.
func ResolveRepositoryNames(ctx *context.Context, orgName string, repos, excludeRepos []string) ([]string, error) {
	repoNames := make([]string, 0)
	if len(repos) == 0 {
		orgRepoNames, err := repo.GetSelectedRepoNames(ctx, orgName)
		if err != nil {
			return nil, err
		}
		repoNames = append(repoNames, orgRepoNames...)
	} else {
		repoNames = append(repoNames, ctx.Config.ActualRepositoryNamesUsingFzf(orgName, repos)...)
	}

	// Apply config include/exclude patterns (consistent with ProcessRepositoriesOperation)
	patternFiltered := make([]string, 0, len(repoNames))
	for _, repoName := range repoNames {
		if ctx.Config.CanSelectRepositoryForProcessing(orgName, repoName) {
			patternFiltered = append(patternFiltered, repoName)
		}
	}
	repoNames = patternFiltered

	filteredRepoNames := make([]string, 0, len(repoNames))
	actualExcludeRepoNames := ctx.Config.ActualRepositoryNamesUsingFzf(orgName, excludeRepos)
	for _, repoName := range repoNames {
		if !slices.Contains(actualExcludeRepoNames, repoName) {
			filteredRepoNames = append(filteredRepoNames, repoName)
		}
	}
	return filteredRepoNames, nil
}

// quiet reports whether the progress bar, repo list and summary banner must be suppressed: when
// the caller asked (Silent, e.g. the TUI) and for --json / --compact, whose stdout has to stay
// machine-readable.
func quiet(ctx *context.Context) bool {
	return ctx.Silent || ctx.JSON || ctx.Compact
}

func ProcessRepositoriesOperation[R OperationResultType](ctx *context.Context, orgName string, repos, excludeRepos []string, operation OperationEnum, operationHandler RepoOperationHandler[R], resultHandler RepoOperationResultHandler[R], errorHandler RepoOperationErrorHandler) error {
	repoNames := make([]string, 0)
	message := RepoOperationConfig[operation]["message"]

	if len(repos) == 0 {
		logger.Flog.Info().Msgf("%s for all configured repositories in %s", message, orgName)
		orgRepoNames, err := repo.GetSelectedRepoNames(ctx, orgName)
		if err != nil {
			logger.Glog.Error().Err(err).Msgf("Error in getting the Repos for the organization %s", orgName)
			return err
		}
		repoNames = append(repoNames, orgRepoNames...)
		if !quiet(ctx) {
			ui.PrintSelectedRepos(message, orgName, nil)
		}
	} else {
		actualRepoNames := ctx.Config.ActualRepositoryNamesUsingFzf(orgName, repos)
		logger.Flog.Info().Str("repos", strings.Join(actualRepoNames, ",")).Msgf("%s for selected repositories in %s", message, orgName)
		repoNames = append(repoNames, actualRepoNames...)
	}

	// Apply config include/exclude pattern filtering even when repos were
	// explicitly provided via -r. This ensures exclude patterns always win
	// and prevents processing repos that are explicitly excluded in config.
	patternFiltered := make([]string, 0, len(repoNames))
	for _, repoName := range repoNames {
		if ctx.Config.CanSelectRepositoryForProcessing(orgName, repoName) {
			patternFiltered = append(patternFiltered, repoName)
		} else {
			logger.Flog.Debug().Str("repo", repoName).Msg("Skipping repo excluded by config pattern")
		}
	}
	repoNames = patternFiltered

	// Exclude repositories explicitly provided via --exclude-repo flag
	filteredRepoNames := make([]string, 0, len(repoNames))
	actualExcludeRepoNames := ctx.Config.ActualRepositoryNamesUsingFzf(orgName, excludeRepos)
	for _, repoName := range repoNames {
		if !slices.Contains(actualExcludeRepoNames, repoName) {
			filteredRepoNames = append(filteredRepoNames, repoName)
		}
	}

	if len(filteredRepoNames) == 0 {
		logger.Flog.Info().Msgf("No repositories to process")
		return nil
	}

	return process(ctx, orgName, filteredRepoNames, operation, operationHandler, resultHandler, errorHandler)
}

func process[R OperationResultType](ctx *context.Context, orgName string, repoNames []string, operation OperationEnum, operationHandler RepoOperationHandler[R], resultHandler RepoOperationResultHandler[R], errorHandler RepoOperationErrorHandler) error {
	startTime := time.Now()
	jobQueue := async.NewAsyncJobQueue[any, any](len(repoNames))
	message := RepoOperationConfig[operation]["message"]

	var bar *ui.ProgressBar
	if quiet(ctx) {
		bar = ui.NewSilentProgressBar(len(repoNames))
	} else {
		bar = ui.NewProgressBar(len(repoNames), fmt.Sprintf("%s for org %s...", message, orgName))
	}

	// Pre-allocate slices for better performance
	successCount := 0
	errorCount := 0
	var mu sync.Mutex

	for i, repoName := range repoNames {
		jobQueue.AddJob(async.AsyncJob[any]{ID: i, JobData: repoName})
	}
	jobQueue.Close()

	noOfWorkers := ctx.Config.NoOfWorkers
	if noOfWorkers == 0 {
		noOfWorkers = 1
	}

	logger.Flog.Info().
		Str("org", orgName).
		Int("totalRepos", len(repoNames)).
		Int("workers", noOfWorkers).
		Str("operation", operation.String()).
		Msg("Starting repository operation")

	jobQueue.Start(
		func(job async.AsyncJob[any]) (any, error) {
			jobStartTime := time.Now()
			response, err := operationHandler(ctx, orgName, job.JobData.(string))
			jobDuration := time.Since(jobStartTime)

			// Update counters
			mu.Lock()
			if err != nil {
				errorCount++
			} else {
				successCount++
			}
			mu.Unlock()

			// Log performance for individual jobs
			logger.Flog.Debug().
				Str("repo", job.JobData.(string)).
				Dur("duration", jobDuration).
				Bool("success", err == nil).
				Msg("Repository operation completed")

			bar.Describe(fmt.Sprintf("Processed %s", job.JobData.(string)))
			bar.Add(1)
			return response, err
		}, func(result async.AsyncJobResult[any, any]) {
			resultHandler(result.JobData.(string), RepoOperationResult[R]{Result: result.Result.(R)})
		}, func(err async.AsyncJobError[any]) {
			errorHandler(err.JobData.(string), err.Error)
		}, noOfWorkers)

	totalDuration := time.Since(startTime)

	if !quiet(ctx) {
		fmt.Println()
		ui.PrintSummaryBanner(len(repoNames), successCount, errorCount, totalDuration)
	}

	logger.Flog.Info().
		Str("org", orgName).
		Int("totalRepos", len(repoNames)).
		Int("successCount", successCount).
		Int("errorCount", errorCount).
		Dur("totalDuration", totalDuration).
		Float64("avgDurationPerRepo", float64(totalDuration.Milliseconds())/float64(len(repoNames))).
		Str("operation", operation.String()).
		Msg("Repository operation completed")

	if errorCount > 0 {
		ctx.HasError = true
		return fmt.Errorf("operation completed with %d errors", errorCount)
	}

	return nil
}
