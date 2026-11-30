// Copyright © 2024 Pradeep Kumar Balakrishnan <pradeep.devlabs@gmail.com>
// SPDX-License-Identifier: MIT

// Package postrelease provides functions for automating post-release workflows
// such as creating hotfix branches and release tags across multiple repositories
// in a GitHub organization.
package postrelease

import (
	"fmt"

	"github.com/pradyb/sgh-cli/internal/model"
	"github.com/pradyb/sgh-cli/internal/processor"
	"github.com/pradyb/sgh-cli/internal/service"
	"github.com/pradyb/sgh-cli/pkg/context"
)

// PostReleaseRequest contains the parameters for a post-release workflow across repositories.
type PostReleaseRequest struct {
	OrgName      string
	RepoNames    []string
	ExcludeRepos []string
	// Ref is the branch, tag or commit SHA to create the hotfix branch and/or tag from.
	Ref        string
	BranchName string // optional: hotfix branch to create
	TagName    string // optional: release tag to create
	Message    string // optional: tag annotation message (defaults to TagName)
}

// ProcessPostRelease executes the post-release workflow for the given request,
// creating a hotfix branch and/or a release tag per repository.
// Returns a slice of PostReleaseResponse results.
func ProcessPostRelease(ctx *context.Context, request PostReleaseRequest) []model.PostReleaseResponse {
	responses := make([]model.PostReleaseResponse, 0)

	processor.ProcessRepositoriesOperation(ctx, request.OrgName, request.RepoNames, request.ExcludeRepos, processor.OperationPostRelease,
		func(ctx *context.Context, orgName, repoName string) (model.PostReleaseResponse, error) {
			result := model.PostReleaseResponse{RepositoryName: repoName}

			// Resolve once so the branch and the tag land on the same commit even if --ref moves.
			sha, err := service.ResolveCommitSHA(ctx, orgName, repoName, request.Ref)
			if err != nil {
				return result, fmt.Errorf("failed to resolve ref %q: %w", request.Ref, err)
			}

			if request.BranchName != "" {
				branchResp, err := service.CreateNewBranchFromCommit(ctx, orgName, repoName, request.BranchName, sha)
				if err != nil {
					return result, fmt.Errorf("failed to create branch %q: %w", request.BranchName, err)
				}
				result.BranchName = request.BranchName
				result.BranchSHA = branchResp.Object.SHA
			}

			if request.TagName != "" {
				msg := request.Message
				if msg == "" {
					msg = request.TagName
				}
				tagResp, err := service.CreateNewTagFromCommit(ctx, orgName, repoName, request.TagName, sha, msg)
				if err != nil {
					if result.BranchName != "" {
						return result, fmt.Errorf("branch %q created, but failed to create tag %q: %w", result.BranchName, request.TagName, err)
					}
					return result, fmt.Errorf("failed to create tag %q: %w", request.TagName, err)
				}
				result.TagName = request.TagName
				result.TagURL = tagResp.Url
				result.TagSHA = tagResp.Object.SHA
			}

			return result, nil
		},
		func(repoName string, result processor.RepoOperationResult[model.PostReleaseResponse]) {
			responses = append(responses, result.Result)
		},
		func(repoName string, err error) {
			responses = append(responses, model.PostReleaseResponse{RepositoryName: repoName, ErrorMessage: err.Error()})
		})

	return responses
}
