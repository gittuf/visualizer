// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package handlers

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/gittuf/visualizer/go-backend/internal/models"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	logger.Sugar = zap.NewNop().Sugar()
	os.Exit(m.Run())
}

func newTestRouter() *gin.Engine {
	router := gin.New()
	router.GET("/health", Health)
	router.POST("/commits", ListCommits)
	router.POST("/metadata", GetMetadata)
	router.POST("/policy-query", QueryPolicy)
	router.POST("/commits-local", ListCommitsLocal)
	router.POST("/metadata-local", GetMetadataLocal)
	router.POST("/policy-query-local", QueryPolicyLocal)
	return router
}

func performRequest(t *testing.T, router *gin.Engine, method, path, rawBody string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, bytes.NewBufferString(rawBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return string(b)
}

func encodeEnvelope(t *testing.T, payloadJSON string) string {
	t.Helper()

	return mustJSON(t, map[string]any{
		"payload":    base64.StdEncoding.EncodeToString([]byte(payloadJSON)),
		"signatures": []any{},
	})
}

func initHandlerTestRepo(t *testing.T, dir string, files map[string]string) string {
	t.Helper()

	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatalf("git.PlainInit: %v", err)
	}

	wt, err := repo.Worktree()
	if err != nil {
		t.Fatalf("repo.Worktree: %v", err)
	}
	f, err := wt.Filesystem.Create("README.md")
	if err != nil {
		t.Fatalf("create README.md: %v", err)
	}
	if _, err := f.Write([]byte("handler test repo\n")); err != nil {
		_ = f.Close()
		t.Fatalf("write README.md: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close README.md: %v", err)
	}
	if _, err := wt.Add("README.md"); err != nil {
		t.Fatalf("wt.Add: %v", err)
	}
	if _, err := wt.Commit("initial commit", &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Setup",
			Email: "setup@example.com",
			When:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}); err != nil {
		t.Fatalf("wt.Commit: %v", err)
	}

	if files == nil {
		return ""
	}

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
	slices.SortFunc(subEntries, func(a, b object.TreeEntry) int {
		return cmp.Compare(a.Name, b.Name)
	})

	metadataTree := &object.Tree{Entries: subEntries}
	encodedMetadataTree := repo.Storer.NewEncodedObject()
	if err := metadataTree.Encode(encodedMetadataTree); err != nil {
		t.Fatalf("encode metadata tree: %v", err)
	}
	metadataTreeHash, err := repo.Storer.SetEncodedObject(encodedMetadataTree)
	if err != nil {
		t.Fatalf("store metadata tree: %v", err)
	}

	rootTree := &object.Tree{
		Entries: []object.TreeEntry{
			{Name: "metadata", Mode: filemode.Dir, Hash: metadataTreeHash},
		},
	}
	encodedRootTree := repo.Storer.NewEncodedObject()
	if err := rootTree.Encode(encodedRootTree); err != nil {
		t.Fatalf("encode root tree: %v", err)
	}
	rootTreeHash, err := repo.Storer.SetEncodedObject(encodedRootTree)
	if err != nil {
		t.Fatalf("store root tree: %v", err)
	}

	sig := object.Signature{
		Name:  "Alice",
		Email: "alice@example.com",
		When:  time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC),
	}
	commitObj := &object.Commit{
		Author:    sig,
		Committer: sig,
		Message:   "Update policy",
		TreeHash:  rootTreeHash,
	}
	encodedCommit := repo.Storer.NewEncodedObject()
	if err := commitObj.Encode(encodedCommit); err != nil {
		t.Fatalf("encode commit: %v", err)
	}
	commitHash, err := repo.Storer.SetEncodedObject(encodedCommit)
	if err != nil {
		t.Fatalf("store commit: %v", err)
	}

	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.ReferenceName("refs/gittuf/policy"), commitHash)); err != nil {
		t.Fatalf("set policy ref: %v", err)
	}

	return commitHash.String()
}

func TestHealth(t *testing.T) {
	router := newTestRouter()
	rec := performRequest(t, router, http.MethodGet, "/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got["status"] != "Looks good!" {
		t.Fatalf("status body = %q, want %q", got["status"], "Looks good!")
	}
}

const (
	testRootPayload    = `{"principals":{"person-1":{"personID":"alice"}}}`
	testTargetsPayload = `{"delegations":{"principals":{"person-1":{"personID":"alice"}},"roles":[{"name":"protect-main","paths":["git:refs/heads/main","src/**"],"principalIDs":["person-1"],"threshold":2}]}}`
)

type handlerErrorCase struct {
	name     string
	endpoint string
	body     string
	wantCode int
	wantErr  string
}

func assertHandlerErrorCases(t *testing.T, router *gin.Engine, cases []handlerErrorCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := performRequest(t, router, http.MethodPost, tc.endpoint, tc.body)
			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, tc.wantCode, rec.Body.String())
			}

			var resp models.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal error response: %v", err)
			}
			if !strings.Contains(resp.Error, tc.wantErr) {
				t.Fatalf("Error = %q, want substring %q", resp.Error, tc.wantErr)
			}
		})
	}
}

type handlerSuccessCase struct {
	commitHash       string
	commitsEndpoint  string
	commitsBody      string
	metadataEndpoint string
	metadataBody     string
	queryEndpoint    string
	queryBody        string
}

func assertHandlerSuccessResponses(t *testing.T, router *gin.Engine, sc handlerSuccessCase) {
	t.Helper()

	t.Run("commits succeeds", func(t *testing.T) {
		rec := performRequest(t, router, http.MethodPost, sc.commitsEndpoint, sc.commitsBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		var commits []models.Commit
		if err := json.Unmarshal(rec.Body.Bytes(), &commits); err != nil {
			t.Fatalf("unmarshal commits: %v", err)
		}
		if len(commits) != 1 || commits[0].Hash != sc.commitHash || commits[0].Message != "Update policy" {
			t.Fatalf("commits = %#v, want hash %s", commits, sc.commitHash)
		}
	})

	t.Run("metadata succeeds", func(t *testing.T) {
		rec := performRequest(t, router, http.MethodPost, sc.metadataEndpoint, sc.metadataBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		var metadata models.MetadataResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &metadata); err != nil {
			t.Fatalf("unmarshal metadata: %v", err)
		}
		if _, ok := metadata["principals"]; !ok {
			t.Fatalf("metadata missing principals key: %#v", metadata)
		}
	})

	t.Run("policy-query succeeds", func(t *testing.T) {
		rec := performRequest(t, router, http.MethodPost, sc.queryEndpoint, sc.queryBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		var resp models.PolicyQueryResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal policy query response: %v", err)
		}
		if resp.MatchedBranch != "main" || resp.MatchedRule != "protect-main" || resp.RequiredApprovals != 2 || !slices.Equal(resp.AuthorizedUsers, []string{"alice"}) {
			t.Fatalf("resp = %#v", resp)
		}
	})
}

func TestLocalHandlers(t *testing.T) {
	baseDir := t.TempDir()
	outsideDir := t.TempDir()
	t.Setenv("LOCAL_REPO_BASE_PATH", baseDir)

	nonGitDir := filepath.Join(baseDir, "not-a-repo")
	if err := os.MkdirAll(nonGitDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	missingPath := filepath.Join(baseDir, "does-not-exist")

	noPolicyRepo := filepath.Join(baseDir, "no-policy")
	initHandlerTestRepo(t, noPolicyRepo, nil)

	validRepo := filepath.Join(baseDir, "valid-repo")
	commitHash := initHandlerTestRepo(t, validRepo, map[string]string{
		"root.json":    encodeEnvelope(t, testRootPayload),
		"targets.json": encodeEnvelope(t, testTargetsPayload),
		"corrupt.json": `{not-json`,
	})

	onlyRootRepo := filepath.Join(baseDir, "only-root-repo")
	onlyRootCommit := initHandlerTestRepo(t, onlyRootRepo, map[string]string{
		"root.json": encodeEnvelope(t, testRootPayload),
	})

	router := newTestRouter()

	assertHandlerErrorCases(t, router, []handlerErrorCase{
		{
			name:     "commits-local invalid json",
			endpoint: "/commits-local",
			body:     "{",
			wantCode: http.StatusBadRequest,
			wantErr:  "Missing 'path' in request body",
		},
		{
			name:     "commits-local outside base path",
			endpoint: "/commits-local",
			body:     mustJSON(t, models.CommitsLocalRequest{Path: outsideDir}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Invalid path",
		},
		{
			name:     "commits-local missing path",
			endpoint: "/commits-local",
			body:     mustJSON(t, models.CommitsLocalRequest{Path: missingPath}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Path does not exist:",
		},
		{
			name:     "commits-local non-git dir",
			endpoint: "/commits-local",
			body:     mustJSON(t, models.CommitsLocalRequest{Path: nonGitDir}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Not a valid Git repository:",
		},
		{
			name:     "commits-local missing policy ref",
			endpoint: "/commits-local",
			body:     mustJSON(t, models.CommitsLocalRequest{Path: noPolicyRepo}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to load commits",
		},
		{
			name:     "metadata-local invalid json",
			endpoint: "/metadata-local",
			body:     "{",
			wantCode: http.StatusBadRequest,
			wantErr:  "Missing 'path', 'commit', or 'file' in request body",
		},
		{
			name:     "metadata-local outside base path",
			endpoint: "/metadata-local",
			body:     mustJSON(t, models.MetadataLocalRequest{Path: outsideDir, Commit: commitHash, File: "root.json"}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Invalid path",
		},
		{
			name:     "metadata-local missing path",
			endpoint: "/metadata-local",
			body:     mustJSON(t, models.MetadataLocalRequest{Path: missingPath, Commit: commitHash, File: "root.json"}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Path does not exist:",
		},
		{
			name:     "metadata-local non-git dir",
			endpoint: "/metadata-local",
			body:     mustJSON(t, models.MetadataLocalRequest{Path: nonGitDir, Commit: commitHash, File: "root.json"}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Not a valid Git repository:",
		},
		{
			name:     "metadata-local missing file returns 404",
			endpoint: "/metadata-local",
			body:     mustJSON(t, models.MetadataLocalRequest{Path: validRepo, Commit: commitHash, File: "missing.json"}),
			wantCode: http.StatusNotFound,
			wantErr:  "Metadata file not found in commit",
		},
		{
			name:     "metadata-local corrupt json returns 500",
			endpoint: "/metadata-local",
			body:     mustJSON(t, models.MetadataLocalRequest{Path: validRepo, Commit: commitHash, File: "corrupt.json"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to fetch metadata",
		},
		{
			name:     "policy-query-local invalid json",
			endpoint: "/policy-query-local",
			body:     "{",
			wantCode: http.StatusBadRequest,
			wantErr:  "Missing 'path', 'commit', 'branch', or 'changedPath' in request body",
		},
		{
			name:     "policy-query-local outside base path",
			endpoint: "/policy-query-local",
			body:     mustJSON(t, models.PolicyQueryLocalRequest{Path: outsideDir, Commit: commitHash, Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Invalid path",
		},
		{
			name:     "policy-query-local missing path",
			endpoint: "/policy-query-local",
			body:     mustJSON(t, models.PolicyQueryLocalRequest{Path: missingPath, Commit: commitHash, Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Path does not exist:",
		},
		{
			name:     "policy-query-local non-git dir",
			endpoint: "/policy-query-local",
			body:     mustJSON(t, models.PolicyQueryLocalRequest{Path: nonGitDir, Commit: commitHash, Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusBadRequest,
			wantErr:  "Not a valid Git repository:",
		},
		{
			name:     "policy-query-local missing root metadata",
			endpoint: "/policy-query-local",
			body:     mustJSON(t, models.PolicyQueryLocalRequest{Path: validRepo, Commit: strings.Repeat("0", 40), Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to decode root metadata",
		},
		{
			name:     "policy-query-local missing targets metadata",
			endpoint: "/policy-query-local",
			body:     mustJSON(t, models.PolicyQueryLocalRequest{Path: onlyRootRepo, Commit: onlyRootCommit, Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to decode targets metadata",
		},
	})

	assertHandlerSuccessResponses(t, router, handlerSuccessCase{
		commitHash:       commitHash,
		commitsEndpoint:  "/commits-local",
		commitsBody:      mustJSON(t, models.CommitsLocalRequest{Path: validRepo}),
		metadataEndpoint: "/metadata-local",
		metadataBody:     mustJSON(t, models.MetadataLocalRequest{Path: validRepo, Commit: commitHash, File: "root.json"}),
		queryEndpoint:    "/policy-query-local",
		queryBody:        mustJSON(t, models.PolicyQueryLocalRequest{Path: validRepo, Commit: commitHash, Branch: "main", ChangedPath: "src/app.go"}),
	})
}

func TestRemoteHandlers(t *testing.T) {
	missingRepo := filepath.Join(t.TempDir(), "missing-repo")
	noPolicyRepo := filepath.Join(t.TempDir(), "no-policy")
	initHandlerTestRepo(t, noPolicyRepo, nil)

	validRepo := filepath.Join(t.TempDir(), "valid-repo")
	commitHash := initHandlerTestRepo(t, validRepo, map[string]string{
		"root.json":    encodeEnvelope(t, testRootPayload),
		"targets.json": encodeEnvelope(t, testTargetsPayload),
		"corrupt.json": `{not-json`,
	})

	onlyRootRepo := filepath.Join(t.TempDir(), "only-root-repo")
	onlyRootCommit := initHandlerTestRepo(t, onlyRootRepo, map[string]string{
		"root.json": encodeEnvelope(t, testRootPayload),
	})

	router := newTestRouter()

	assertHandlerErrorCases(t, router, []handlerErrorCase{
		{
			name:     "commits invalid json",
			endpoint: "/commits",
			body:     "{",
			wantCode: http.StatusBadRequest,
			wantErr:  "Missing 'url' in request body",
		},
		{
			name:     "commits missing repo returns 500",
			endpoint: "/commits",
			body:     mustJSON(t, models.CommitsRequest{URL: missingRepo}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to clone or fetch repository",
		},
		{
			name:     "commits missing policy ref returns 500",
			endpoint: "/commits",
			body:     mustJSON(t, models.CommitsRequest{URL: noPolicyRepo}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to clone or fetch repository",
		},
		{
			name:     "metadata invalid json",
			endpoint: "/metadata",
			body:     "{",
			wantCode: http.StatusBadRequest,
			wantErr:  "Missing 'url', 'commit', or 'file' in request body",
		},
		{
			name:     "metadata clone error returns 500",
			endpoint: "/metadata",
			body:     mustJSON(t, models.MetadataRequest{URL: missingRepo, Commit: commitHash, File: "root.json"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to clone or fetch repository",
		},
		{
			name:     "metadata missing file returns 404",
			endpoint: "/metadata",
			body:     mustJSON(t, models.MetadataRequest{URL: validRepo, Commit: commitHash, File: "missing.json"}),
			wantCode: http.StatusNotFound,
			wantErr:  "Metadata file not found in commit",
		},
		{
			name:     "metadata corrupt json returns 500",
			endpoint: "/metadata",
			body:     mustJSON(t, models.MetadataRequest{URL: validRepo, Commit: commitHash, File: "corrupt.json"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to decode metadata",
		},
		{
			name:     "policy-query invalid json",
			endpoint: "/policy-query",
			body:     "{",
			wantCode: http.StatusBadRequest,
			wantErr:  "Missing 'url', 'commit', 'branch', or 'changedPath' in request body",
		},
		{
			name:     "policy-query clone error returns 500",
			endpoint: "/policy-query",
			body:     mustJSON(t, models.PolicyQueryRequest{URL: missingRepo, Commit: commitHash, Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to clone or fetch repository",
		},
		{
			name:     "policy-query missing root metadata returns 500",
			endpoint: "/policy-query",
			body:     mustJSON(t, models.PolicyQueryRequest{URL: validRepo, Commit: strings.Repeat("0", 40), Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to decode root metadata",
		},
		{
			name:     "policy-query missing targets metadata returns 500",
			endpoint: "/policy-query",
			body:     mustJSON(t, models.PolicyQueryRequest{URL: onlyRootRepo, Commit: onlyRootCommit, Branch: "main", ChangedPath: "src/app.go"}),
			wantCode: http.StatusInternalServerError,
			wantErr:  "Failed to decode targets metadata",
		},
	})

	assertHandlerSuccessResponses(t, router, handlerSuccessCase{
		commitHash:       commitHash,
		commitsEndpoint:  "/commits",
		commitsBody:      mustJSON(t, models.CommitsRequest{URL: validRepo}),
		metadataEndpoint: "/metadata",
		metadataBody:     mustJSON(t, models.MetadataRequest{URL: validRepo, Commit: commitHash, File: "root.json"}),
		queryEndpoint:    "/policy-query",
		queryBody:        mustJSON(t, models.PolicyQueryRequest{URL: validRepo, Commit: commitHash, Branch: "main", ChangedPath: "src/app.go"}),
	})
}
