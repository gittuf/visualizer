// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gittuf/visualizer/go-backend/internal/models"
)

func TestCloneAndFetchRepo(t *testing.T) {
	t.Parallel()

	t.Run("clones repository, fetches policy ref, and cleans up", func(t *testing.T) {
		t.Parallel()

		upstreamDir, hashes := initTestRepoWithPolicy(t, []testPolicyCommit{
			{
				message: "Initialize policy",
				author:  "Alice",
				when:    time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC),
				files: map[string]string{
					"root.json": encodeEnvelope(t, `{"version":1}`),
				},
			},
		})

		clonedDir, cleanup, err := CloneAndFetchRepo(upstreamDir)
		if err != nil {
			t.Fatalf("CloneAndFetchRepo() unexpected error: %v", err)
		}
		t.Cleanup(cleanup)

		if _, statErr := os.Stat(clonedDir); statErr != nil {
			t.Fatalf("cloned directory missing: %v", statErr)
		}

		commits, err := GetPolicyCommits(clonedDir)
		if err != nil {
			t.Fatalf("GetPolicyCommits() unexpected error: %v", err)
		}
		if len(commits) != 1 || commits[0].Hash != hashes[0].String() {
			t.Fatalf("commits = %#v, want hash %s", commits, hashes[0].String())
		}

		cleanup()
		if _, statErr := os.Stat(clonedDir); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("cleanup() did not remove %s (err=%v)", clonedDir, statErr)
		}
	})

	t.Run("returns error when upstream lacks policy ref", func(t *testing.T) {
		t.Parallel()

		upstreamDir, _ := initTestRepoWithPolicy(t, nil)

		clonedDir, cleanup, err := CloneAndFetchRepo(upstreamDir)
		if cleanup != nil {
			t.Cleanup(cleanup)
		}
		if err == nil {
			t.Fatalf("CloneAndFetchRepo() expected error for missing refs/gittuf/policy, got dir %q", clonedDir)
		}
		if !strings.Contains(err.Error(), "failed to fetch refs/gittuf/policy") {
			t.Fatalf("error = %q, want substring %q", err.Error(), "failed to fetch refs/gittuf/policy")
		}
	})

	t.Run("returns error when repository cannot be cloned", func(t *testing.T) {
		t.Parallel()

		missingRepo := filepath.Join(t.TempDir(), "does-not-exist")
		_, cleanup, err := CloneAndFetchRepo(missingRepo)
		if cleanup != nil {
			t.Cleanup(cleanup)
		}
		if err == nil {
			t.Fatal("CloneAndFetchRepo() expected error for missing repository")
		}
		if !strings.Contains(err.Error(), "failed to clone repository") {
			t.Fatalf("error = %q, want substring %q", err.Error(), "failed to clone repository")
		}
	})
}

func TestGetCommits(t *testing.T) {
	t.Parallel()

	getters := []struct {
		name string
		fn   func(string) ([]models.Commit, error)
	}{
		{name: "GetPolicyCommits", fn: GetPolicyCommits},
		{name: "GetLocalCommits", fn: GetLocalCommits},
	}

	for _, getter := range getters {
		t.Run(getter.name, func(t *testing.T) {
			t.Parallel()

			repoDir, hashes := initTestRepoWithPolicy(t, []testPolicyCommit{
				{
					message: "Initial root metadata\n",
					author:  "Alice",
					when:    time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC),
					files: map[string]string{
						"root.json": encodeEnvelope(t, `{"version":1}`),
					},
				},
				{
					message: "  Add rule for main  \n",
					author:  "Bob",
					when:    time.Date(2026, 2, 2, 12, 30, 0, 0, time.UTC),
					files: map[string]string{
						"targets.json": encodeEnvelope(t, `{"version":2}`),
					},
				},
			})

			commits, err := getter.fn(repoDir)
			if err != nil {
				t.Fatalf("%s() unexpected error: %v", getter.name, err)
			}
			if len(commits) != 2 {
				t.Fatalf("len(commits) = %d, want 2", len(commits))
			}

			if commits[0].Hash != hashes[1].String() {
				t.Errorf("commits[0].Hash = %q, want %q", commits[0].Hash, hashes[1].String())
			}
			if commits[0].Message != "Add rule for main" {
				t.Errorf("commits[0].Message = %q, want trimmed message", commits[0].Message)
			}
			if commits[0].Author != "Bob" {
				t.Errorf("commits[0].Author = %q, want %q", commits[0].Author, "Bob")
			}
			wantDate := time.Date(2026, 2, 2, 12, 30, 0, 0, time.UTC)
			if !commits[0].Date.Equal(wantDate) {
				t.Errorf("commits[0].Date = %v, want %v", commits[0].Date, wantDate)
			}
			if commits[1].Hash != hashes[0].String() {
				t.Errorf("commits[1].Hash = %q, want %q", commits[1].Hash, hashes[0].String())
			}

			noPolicyDir, _ := initTestRepoWithPolicy(t, nil)
			if _, err := getter.fn(noPolicyDir); err == nil || !strings.Contains(err.Error(), "policy ref not found") {
				t.Fatalf("%s() missing policy ref error = %v, want substring %q", getter.name, err, "policy ref not found")
			}

			missingDir := filepath.Join(t.TempDir(), "missing")
			if _, err := getter.fn(missingDir); err == nil || !strings.Contains(err.Error(), "failed to open repository") {
				t.Fatalf("%s() missing repo error = %v, want substring %q", getter.name, err, "failed to open repository")
			}
		})
	}
}
