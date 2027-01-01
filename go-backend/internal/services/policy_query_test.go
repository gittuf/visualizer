package services

import (
	"slices"
	"testing"

	"github.com/gittuf/visualizer/go-backend/internal/models"
)

func TestQueryPolicyUsesNormalizedRoles(t *testing.T) {
	t.Parallel()
	root := models.MetadataResponse{
		"principals": map[string]interface{}{
			"key-1": map[string]interface{}{},
		},
	}
	targets := models.MetadataResponse{
		"delegations": map[string]interface{}{
			"principals": map[string]interface{}{
				"person-1": map[string]interface{}{"personID": "alice"},
			},
			"roles": []interface{}{
				map[string]interface{}{
					"name":         "protect-main",
					"paths":        []interface{}{"git:refs/heads/main", "src/**"},
					"principalIDs": []interface{}{"person-1"},
					"threshold":    float64(2),
				},
				map[string]interface{}{
					"name":  "gittuf-allow-rule",
					"paths": []interface{}{"*"},
				},
			},
		},
	}

	response := QueryPolicy(root, targets, "main", "src/app.go")

	if response.MatchedRule != "protect-main" {
		t.Fatalf("MatchedRule = %q, want %q", response.MatchedRule, "protect-main")
	}
	if response.RequiredApprovals != 2 {
		t.Fatalf("RequiredApprovals = %d, want %d", response.RequiredApprovals, 2)
	}
	if len(response.AuthorizedUsers) != 2 || response.AuthorizedUsers[0] != "alice" || response.AuthorizedUsers[1] != "Anyone" {
		t.Fatalf("AuthorizedUsers = %#v, want %#v", response.AuthorizedUsers, []string{"alice", "Anyone"})
	}
}

func TestQueryPolicyEdgeCases(t *testing.T) {
	t.Parallel()

	root := models.MetadataResponse{
		"principals": map[string]any{
			"root-key-1": map[string]any{},
		},
	}
	targets := models.MetadataResponse{
		"delegations": map[string]any{
			"principals": map[string]any{
				"person-1": map[string]any{"personID": "alice"},
				"key-2":    map[string]any{},
			},
			"roles": []any{
				map[string]any{
					"name":         "protect-tags",
					"paths":        []any{"git:refs/tags/v*"},
					"principalIds": []any{"person-1"},
					"threshold":    float64(1),
				},
				map[string]any{
					"name": "protect-docs",
					"paths": []any{
						"docs/**",
					},
					"authorizedPrincipalIDs": []any{
						map[string]any{"keyid": "root-key-1"},
						map[string]any{"id": "person-1"},
					},
					"threshold": float64(2),
				},
				map[string]any{
					"name": "protect-docs-admins",
					"paths": []any{
						"git:refs/heads/main",
						"docs/*.md",
					},
					"principals": []any{
						map[string]any{"principalId": "key-2"},
						map[string]any{"id": "person-1"},
					},
					"threshold": float64(3),
				},
			},
		},
	}

	tests := []struct {
		name        string
		branch      string
		changedPath string
		wantRule    string
		wantCount   int
		wantUsers   []string
	}{
		{
			name:        "matches git ref rule directly",
			branch:      "main",
			changedPath: "git:refs/tags/v1.0.0",
			wantRule:    "protect-tags",
			wantCount:   1,
			wantUsers:   []string{"alice"},
		},
		{
			name:        "aggregates matching roles, deduplicates users, and takes max threshold",
			branch:      "main",
			changedPath: "docs/guide.md",
			wantRule:    "protect-docs-admins",
			wantCount:   3,
			wantUsers:   []string{"root-key-1", "alice", "key-2"},
		},
		{
			name:        "recursive wildcard matches on non-main branch without branch restriction",
			branch:      "feature",
			changedPath: "docs/nested/page.txt",
			wantRule:    "protect-docs",
			wantCount:   2,
			wantUsers:   []string{"root-key-1", "alice"},
		},
		{
			name:        "non-matching path returns defaults",
			branch:      "main",
			changedPath: "unrelated/file.go",
			wantRule:    "unrelated/file.go",
			wantCount:   0,
			wantUsers:   []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := QueryPolicy(root, targets, tc.branch, tc.changedPath)
			if got.MatchedBranch != tc.branch {
				t.Errorf("MatchedBranch = %q, want %q", got.MatchedBranch, tc.branch)
			}
			if got.MatchedRule != tc.wantRule {
				t.Errorf("MatchedRule = %q, want %q", got.MatchedRule, tc.wantRule)
			}
			if got.RequiredApprovals != tc.wantCount {
				t.Errorf("RequiredApprovals = %d, want %d", got.RequiredApprovals, tc.wantCount)
			}
			if !slices.Equal(got.AuthorizedUsers, tc.wantUsers) {
				t.Errorf("AuthorizedUsers = %#v, want %#v", got.AuthorizedUsers, tc.wantUsers)
			}
		})
	}

	t.Run("handles nil metadata, allow-rule precedence, principal overrides, and unknown principals", func(t *testing.T) {
		t.Parallel()

		nilResult := QueryPolicy(nil, nil, "main", "README.md")
		if nilResult.MatchedRule != "README.md" || nilResult.RequiredApprovals != 0 || len(nilResult.AuthorizedUsers) != 0 {
			t.Fatalf("QueryPolicy(nil, nil) = %#v, want defaults", nilResult)
		}

		overrideRoot := models.MetadataResponse{
			"principals": map[string]any{
				"key-1": map[string]any{},
			},
		}
		overrideTargets := models.MetadataResponse{
			"delegations": map[string]any{
				"principals": map[string]any{
					"key-1": map[string]any{"personID": "charlie"},
				},
				"roles": []any{
					map[string]any{
						"name":  "gittuf-allow-rule",
						"paths": []any{"*"},
					},
					map[string]any{
						"name":         "specific-rule",
						"paths":        []any{"app.go"},
						"principalIDs": []any{"key-1", "unknown-id"},
						"threshold":    float64(1),
					},
				},
			},
		}

		got := QueryPolicy(overrideRoot, overrideTargets, "main", "app.go")
		if got.MatchedRule != "specific-rule" {
			t.Errorf("MatchedRule = %q, want %q", got.MatchedRule, "specific-rule")
		}
		if got.RequiredApprovals != 1 {
			t.Errorf("RequiredApprovals = %d, want 1", got.RequiredApprovals)
		}
		if !slices.Equal(got.AuthorizedUsers, []string{"Anyone", "charlie"}) {
			t.Errorf("AuthorizedUsers = %#v, want %#v", got.AuthorizedUsers, []string{"Anyone", "charlie"})
		}

		allowOnly := QueryPolicy(overrideRoot, overrideTargets, "main", "other.go")
		if allowOnly.MatchedRule != "gittuf-allow-rule" || !slices.Equal(allowOnly.AuthorizedUsers, []string{"Anyone"}) {
			t.Errorf("allowOnly = %#v, want gittuf-allow-rule and [Anyone]", allowOnly)
		}
	})
}
