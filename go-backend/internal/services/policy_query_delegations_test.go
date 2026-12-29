// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/gittuf/visualizer/go-backend/internal/models"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"go.uber.org/zap"
)

func policyRule(name string, paths []string, principalIDs []string, threshold int) map[string]interface{} {
	rule := map[string]interface{}{
		"name":      name,
		"threshold": float64(threshold),
	}
	pathValues := make([]interface{}, 0, len(paths))
	for _, p := range paths {
		pathValues = append(pathValues, p)
	}
	rule["paths"] = pathValues

	principalValues := make([]interface{}, 0, len(principalIDs))
	for _, id := range principalIDs {
		principalValues = append(principalValues, id)
	}
	rule["principalIDs"] = principalValues

	return rule
}

func policyRuleFile(principals map[string]interface{}, rules ...map[string]interface{}) models.MetadataResponse {
	ruleValues := make([]interface{}, 0, len(rules)+1)
	for _, rule := range rules {
		ruleValues = append(ruleValues, rule)
	}
	ruleValues = append(ruleValues, map[string]interface{}{
		"name":  "gittuf-allow-rule",
		"paths": []interface{}{"*"},
	})

	return models.MetadataResponse{
		"delegations": map[string]interface{}{
			"principals": principals,
			"roles":      ruleValues,
		},
	}
}

func TestQueryPolicyProtectedPathDoesNotListAnyone(t *testing.T) {
	root := models.MetadataResponse{
		"principals": map[string]interface{}{
			"key-1": map[string]interface{}{},
		},
	}
	targets := policyRuleFile(
		map[string]interface{}{
			"person-1": map[string]interface{}{"personID": "alice"},
			"person-2": map[string]interface{}{"personID": "bob"},
		},
		policyRule("protect-src", []string{"git:refs/heads/main", "src/**"}, []string{"person-1", "person-2"}, 2),
	)

	response := QueryPolicy(root, targets, "main", "src/app.go")

	if response.MatchedRule != "protect-src" {
		t.Fatalf("MatchedRule = %q, want %q", response.MatchedRule, "protect-src")
	}
	if response.RequiredApprovals != 2 {
		t.Fatalf("RequiredApprovals = %d, want %d", response.RequiredApprovals, 2)
	}
	if !slices.Equal(response.AuthorizedUsers, []string{"alice", "bob"}) {
		t.Fatalf("AuthorizedUsers = %#v, want %#v", response.AuthorizedUsers, []string{"alice", "bob"})
	}
}

func TestQueryPolicyUnprotectedPathListsAnyone(t *testing.T) {
	root := models.MetadataResponse{}
	targets := policyRuleFile(
		map[string]interface{}{
			"person-1": map[string]interface{}{"personID": "alice"},
		},
		policyRule("protect-src", []string{"git:refs/heads/main", "src/**"}, []string{"person-1"}, 1),
	)

	response := QueryPolicy(root, targets, "main", "docs/readme.md")

	if response.MatchedRule != "gittuf-allow-rule" {
		t.Fatalf("MatchedRule = %q, want %q", response.MatchedRule, "gittuf-allow-rule")
	}
	if !slices.Equal(response.AuthorizedUsers, []string{"Anyone"}) {
		t.Fatalf("AuthorizedUsers = %#v, want %#v", response.AuthorizedUsers, []string{"Anyone"})
	}
}

func TestQueryPolicyWithDelegations(t *testing.T) {
	root := models.MetadataResponse{}
	targets := policyRuleFile(
		map[string]interface{}{
			"person-1": map[string]interface{}{"personID": "alice"},
		},
		policyRule("protect-src", []string{"src/**"}, []string{"person-1"}, 1),
		policyRule("team-docs", []string{"docs/**"}, []string{"person-1"}, 1),
	)
	delegated := map[string]models.MetadataResponse{
		"team-docs": policyRuleFile(
			map[string]interface{}{
				"person-2": map[string]interface{}{"personID": "bob"},
				"person-3": map[string]interface{}{"personID": "carol"},
			},
			policyRule("protect-docs-guides", []string{"docs/guides/**"}, []string{"person-2", "person-3"}, 2),
		),
	}

	t.Run("rule in delegated policy file protects the path", func(t *testing.T) {
		response := QueryPolicyWithDelegations(root, targets, delegated, "main", "docs/guides/intro.md")

		if response.MatchedRule != "protect-docs-guides" {
			t.Fatalf("MatchedRule = %q, want %q", response.MatchedRule, "protect-docs-guides")
		}
		if response.RequiredApprovals != 2 {
			t.Fatalf("RequiredApprovals = %d, want %d", response.RequiredApprovals, 2)
		}
		if !slices.Equal(response.AuthorizedUsers, []string{"alice", "bob", "carol"}) {
			t.Fatalf("AuthorizedUsers = %#v, want %#v", response.AuthorizedUsers, []string{"alice", "bob", "carol"})
		}
	})

	t.Run("path only covered by the delegated allow rule", func(t *testing.T) {
		response := QueryPolicyWithDelegations(root, targets, delegated, "main", "docs/index.md")

		if response.MatchedRule != "team-docs" {
			t.Fatalf("MatchedRule = %q, want %q", response.MatchedRule, "team-docs")
		}
		if !slices.Equal(response.AuthorizedUsers, []string{"alice"}) {
			t.Fatalf("AuthorizedUsers = %#v, want %#v", response.AuthorizedUsers, []string{"alice"})
		}
	})

	t.Run("delegated policy file is not entered when its rule does not match", func(t *testing.T) {
		response := QueryPolicyWithDelegations(root, targets, delegated, "main", "src/app.go")

		if response.MatchedRule != "protect-src" {
			t.Fatalf("MatchedRule = %q, want %q", response.MatchedRule, "protect-src")
		}
		if !slices.Equal(response.AuthorizedUsers, []string{"alice"}) {
			t.Fatalf("AuthorizedUsers = %#v, want %#v", response.AuthorizedUsers, []string{"alice"})
		}
	})
}

func writePolicyCommit(t *testing.T, files map[string]models.MetadataResponse) (string, string) {
	t.Helper()

	repoPath := t.TempDir()
	repo, err := git.PlainInit(repoPath, false)
	if err != nil {
		t.Fatalf("init repository: %v", err)
	}

	store := repo.Storer
	metadataTree := object.Tree{}
	for name, metadata := range files {
		payload, err := json.Marshal(metadata)
		if err != nil {
			t.Fatalf("marshal %s: %v", name, err)
		}
		envelope, err := json.Marshal(map[string]interface{}{
			"payload":    base64.StdEncoding.EncodeToString(payload),
			"signatures": []interface{}{},
		})
		if err != nil {
			t.Fatalf("marshal envelope for %s: %v", name, err)
		}

		blob := store.NewEncodedObject()
		blob.SetType(plumbing.BlobObject)
		writer, err := blob.Writer()
		if err != nil {
			t.Fatalf("write blob for %s: %v", name, err)
		}
		if _, err := writer.Write(envelope); err != nil {
			t.Fatalf("write blob for %s: %v", name, err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("close blob for %s: %v", name, err)
		}
		hash, err := store.SetEncodedObject(blob)
		if err != nil {
			t.Fatalf("store blob for %s: %v", name, err)
		}
		metadataTree.Entries = append(metadataTree.Entries, object.TreeEntry{
			Name: name,
			Mode: 0o644,
			Hash: hash,
		})
	}
	sort.Slice(metadataTree.Entries, func(i, j int) bool {
		return metadataTree.Entries[i].Name < metadataTree.Entries[j].Name
	})

	metadataObject := store.NewEncodedObject()
	if err := metadataTree.Encode(metadataObject); err != nil {
		t.Fatalf("encode metadata tree: %v", err)
	}
	metadataHash, err := store.SetEncodedObject(metadataObject)
	if err != nil {
		t.Fatalf("store metadata tree: %v", err)
	}

	rootTree := object.Tree{Entries: []object.TreeEntry{{
		Name: "metadata",
		Mode: 0o40000,
		Hash: metadataHash,
	}}}
	rootObject := store.NewEncodedObject()
	if err := rootTree.Encode(rootObject); err != nil {
		t.Fatalf("encode root tree: %v", err)
	}
	rootHash, err := store.SetEncodedObject(rootObject)
	if err != nil {
		t.Fatalf("store root tree: %v", err)
	}

	signature := object.Signature{Name: "test", Email: "test@example.com", When: time.Unix(0, 0)}
	commit := &object.Commit{
		Author:    signature,
		Committer: signature,
		Message:   "policy",
		TreeHash:  rootHash,
	}
	commitObject := store.NewEncodedObject()
	if err := commit.Encode(commitObject); err != nil {
		t.Fatalf("encode commit: %v", err)
	}
	commitHash, err := store.SetEncodedObject(commitObject)
	if err != nil {
		t.Fatalf("store commit: %v", err)
	}

	return repoPath, commitHash.String()
}

func TestLoadDelegatedPolicies(t *testing.T) {
	if logger.Sugar == nil {
		logger.Sugar = zap.NewNop().Sugar()
	}

	targets := policyRuleFile(
		map[string]interface{}{
			"person-1": map[string]interface{}{"personID": "alice"},
		},
		policyRule("protect-src", []string{"src/**"}, []string{"person-1"}, 1),
		policyRule("team-docs", []string{"docs/**"}, []string{"person-1"}, 1),
	)
	teamDocs := policyRuleFile(
		map[string]interface{}{
			"person-2": map[string]interface{}{"personID": "bob"},
		},
		policyRule("team-guides", []string{"docs/guides/**"}, []string{"person-2"}, 1),
	)
	teamGuides := policyRuleFile(
		map[string]interface{}{
			"person-3": map[string]interface{}{"personID": "carol"},
		},
		policyRule("protect-guides", []string{"docs/guides/**"}, []string{"person-3"}, 1),
	)

	repoPath, commitHash := writePolicyCommit(t, map[string]models.MetadataResponse{
		"targets.json":     targets,
		"team-docs.json":   teamDocs,
		"team-guides.json": teamGuides,
	})

	delegated := LoadDelegatedPolicies(repoPath, commitHash, targets)

	if len(delegated) != 2 {
		t.Fatalf("loaded %d delegated policy files, want 2: %v", len(delegated), delegated)
	}
	if _, ok := delegated["team-docs"]; !ok {
		t.Fatalf("team-docs was not loaded")
	}
	if _, ok := delegated["team-guides"]; !ok {
		t.Fatalf("team-guides, delegated from team-docs, was not loaded")
	}

	response := QueryPolicyWithDelegations(models.MetadataResponse{}, targets, delegated, "main", "docs/guides/intro.md")
	if !slices.Equal(response.AuthorizedUsers, []string{"alice", "bob", "carol"}) {
		t.Fatalf("AuthorizedUsers = %#v, want %#v", response.AuthorizedUsers, []string{"alice", "bob", "carol"})
	}
}
