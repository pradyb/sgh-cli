// Copyright © 2024 Pradeep Kumar Balakrishnan <pradeep.devlabs@gmail.com>
// SPDX-License-Identifier: MIT

package servicetest

import (
	"strings"

	"github.com/pradyb/sgh-cli/internal/testutils"
)

// RepoSearchBody is a GraphQL search response listing the given repos, shaped for
// model.SearchRepositoriesQuery (what repo.GetSelectedRepoNames reads). Serve it on
// /graphql to exercise a command's "no -r" path against a known set of org repos.
func RepoSearchBody(names ...string) map[string]any {
	edges := make([]map[string]any, 0, len(names))
	for _, name := range names {
		edges = append(edges, map[string]any{"node": map[string]any{
			"name":             name,
			"defaultBranchRef": map[string]any{"name": "main"},
		}})
	}
	return map[string]any{"data": map[string]any{"search": map[string]any{
		"repositoryCount": len(names),
		"pageInfo":        map[string]any{"endCursor": "", "hasNextPage": false},
		"edges":           edges,
	}}}
}

// RequestedRepo reports whether any request recorded by mockServer was made to
// /repos/<org>/<repo>/...
func RequestedRepo(mockServer *testutils.MockGitHubServer, org, repo string) bool {
	prefix := "/repos/" + org + "/" + repo + "/"
	for _, r := range mockServer.GetRequests() {
		if strings.HasPrefix(r.Path, prefix) {
			return true
		}
	}
	return false
}
