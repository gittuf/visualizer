// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	logger.Sugar = zap.NewNop().Sugar()
	os.Exit(m.Run())
}

type testPolicyCommit struct {
	message string
	author  string
	when    time.Time
	files   map[string]string // filename directly under metadata/
}

func encodeEnvelope(t *testing.T, payloadJSON string) string {
	t.Helper()

	envelope := map[string]any{
		"payload":    base64.StdEncoding.EncodeToString([]byte(payloadJSON)),
		"signatures": []any{},
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	return string(encoded)
}

func initTestRepoWithPolicy(t *testing.T, policyCommits []testPolicyCommit) (string, []plumbing.Hash) {
	t.Helper()

	repoDir := t.TempDir()
	repo, err := git.PlainInit(repoDir, false)
	if err != nil {
		t.Fatalf("git.PlainInit: %v", err)
	}

	// Create an initial commit on HEAD so git.PlainClone can clone this repo.
	wt, err := repo.Worktree()
	if err != nil {
		t.Fatalf("repo.Worktree: %v", err)
	}
	readme, err := wt.Filesystem.Create("README.md")
	if err != nil {
		t.Fatalf("create README.md: %v", err)
	}
	if _, err := readme.Write([]byte("test repo\n")); err != nil {
		_ = readme.Close()
		t.Fatalf("write README.md: %v", err)
	}
	if err := readme.Close(); err != nil {
		t.Fatalf("close README.md: %v", err)
	}
	if _, err := wt.Add("README.md"); err != nil {
		t.Fatalf("wt.Add: %v", err)
	}
	if _, err := wt.Commit("initial commit", &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Test User",
			Email: "test@example.com",
			When:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}); err != nil {
		t.Fatalf("wt.Commit: %v", err)
	}

	if len(policyCommits) == 0 {
		return repoDir, nil
	}

	hashes := make([]plumbing.Hash, 0, len(policyCommits))
	var parentHashes []plumbing.Hash
	for _, spec := range policyCommits {
		treeHash := writeMetadataTree(t, repo, spec.files)
		sig := object.Signature{
			Name:  spec.author,
			Email: "policy@example.com",
			When:  spec.when,
		}
		commitObj := &object.Commit{
			Author:       sig,
			Committer:    sig,
			Message:      spec.message,
			TreeHash:     treeHash,
			ParentHashes: parentHashes,
		}
		encoded := repo.Storer.NewEncodedObject()
		if err := commitObj.Encode(encoded); err != nil {
			t.Fatalf("encode commit: %v", err)
		}
		commitHash, err := repo.Storer.SetEncodedObject(encoded)
		if err != nil {
			t.Fatalf("store commit: %v", err)
		}
		hashes = append(hashes, commitHash)
		parentHashes = []plumbing.Hash{commitHash}
	}

	tip := hashes[len(hashes)-1]
	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.ReferenceName("refs/gittuf/policy"), tip)); err != nil {
		t.Fatalf("set refs/gittuf/policy: %v", err)
	}

	return repoDir, hashes
}

func writeMetadataTree(t *testing.T, repo *git.Repository, files map[string]string) plumbing.Hash {
	t.Helper()

	subEntries := make([]object.TreeEntry, 0, len(files))
	for name, content := range files {
		blobObj := repo.Storer.NewEncodedObject()
		blobObj.SetType(plumbing.BlobObject)
		w, err := blobObj.Writer()
		if err != nil {
			t.Fatalf("blob writer: %v", err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			_ = w.Close()
			t.Fatalf("write blob: %v", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close blob: %v", err)
		}
		blobHash, err := repo.Storer.SetEncodedObject(blobObj)
		if err != nil {
			t.Fatalf("store blob: %v", err)
		}
		subEntries = append(subEntries, object.TreeEntry{
			Name: name,
			Mode: filemode.Regular,
			Hash: blobHash,
		})
	}

	metadataTreeHash := encodeTree(t, repo, subEntries)
	return encodeTree(t, repo, []object.TreeEntry{
		{
			Name: "metadata",
			Mode: filemode.Dir,
			Hash: metadataTreeHash,
		},
	})
}

func encodeTree(t *testing.T, repo *git.Repository, entries []object.TreeEntry) plumbing.Hash {
	t.Helper()

	slices.SortFunc(entries, func(a, b object.TreeEntry) int {
		return cmp.Compare(a.Name, b.Name)
	})
	treeObj := &object.Tree{Entries: entries}
	encoded := repo.Storer.NewEncodedObject()
	if err := treeObj.Encode(encoded); err != nil {
		t.Fatalf("encode tree: %v", err)
	}
	hash, err := repo.Storer.SetEncodedObject(encoded)
	if err != nil {
		t.Fatalf("store tree: %v", err)
	}
	return hash
}
