// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGetAbsolutePath(t *testing.T) {
	t.Parallel()

	basePath := filepath.Join(string(filepath.Separator), "tmp", "workspace")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "accepts path under allowed base",
			input: filepath.Join(basePath, "repo"),
			want:  filepath.Join(basePath, "repo"),
		},
		{
			name:  "accepts nested path under allowed base",
			input: filepath.Join(basePath, "team", "repo"),
			want:  filepath.Join(basePath, "team", "repo"),
		},
		{
			name:    "rejects path outside allowed base",
			input:   filepath.Join(string(filepath.Separator), "tmp", "other", "repo"),
			wantErr: true,
		},
		{
			name:    "rejects url style path",
			input:   "https://evil.example/repo",
			wantErr: true,
		},
		{
			name:    "rejects unc path",
			input:   "\\\\server\\share\\repo",
			wantErr: true,
		},
		{
			name:    "rejects empty path",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "rejects relative path",
			input:   "repo",
			wantErr: true,
		},
		{
			name:    "rejects escaping traversal",
			input:   basePath + string(filepath.Separator) + ".." + string(filepath.Separator) + ".." + string(filepath.Separator) + "other",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveLocalRepoPath(tt.input, basePath)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("resolveLocalRepoPath(%q) expected error", tt.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("resolveLocalRepoPath(%q) unexpected error: %v", tt.input, err)
			}

			if got != tt.want {
				t.Fatalf("resolveLocalRepoPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestGetAbsolutePathWithEnv(t *testing.T) {
	t.Run("uses LOCAL_REPO_BASE_PATH when set", func(t *testing.T) {
		baseDir := t.TempDir()
		t.Setenv("LOCAL_REPO_BASE_PATH", baseDir)

		repoPath := filepath.Join(baseDir, "project", "repo")
		got, err := GetAbsolutePath(repoPath)
		if err != nil {
			t.Fatalf("GetAbsolutePath() unexpected error: %v", err)
		}
		if got != repoPath {
			t.Fatalf("GetAbsolutePath() = %q, want %q", got, repoPath)
		}

		outside := filepath.Join(t.TempDir(), "other")
		if _, err := GetAbsolutePath(outside); !errors.Is(err, ErrInvalidLocalPath) {
			t.Fatalf("GetAbsolutePath(outside) error = %v, want %v", err, ErrInvalidLocalPath)
		}
	})

	t.Run("falls back to user home directory when LOCAL_REPO_BASE_PATH is blank", func(t *testing.T) {
		homeDir := t.TempDir()
		t.Setenv("LOCAL_REPO_BASE_PATH", "   ")
		t.Setenv("HOME", homeDir)
		t.Setenv("USERPROFILE", homeDir)

		repoPath := filepath.Join(homeDir, "src", "repo")
		got, err := GetAbsolutePath(repoPath)
		if err != nil {
			t.Fatalf("GetAbsolutePath() unexpected error: %v", err)
		}
		if got != repoPath {
			t.Fatalf("GetAbsolutePath() = %q, want %q", got, repoPath)
		}

		outside := filepath.Join(t.TempDir(), "outside")
		if _, err := GetAbsolutePath(outside); !errors.Is(err, ErrInvalidLocalPath) {
			t.Fatalf("GetAbsolutePath(outside) error = %v, want %v", err, ErrInvalidLocalPath)
		}
	})

	t.Run("rejects relative LOCAL_REPO_BASE_PATH", func(t *testing.T) {
		t.Setenv("LOCAL_REPO_BASE_PATH", "relative/base")

		if _, err := GetAbsolutePath(filepath.Join(t.TempDir(), "repo")); !errors.Is(err, ErrInvalidLocalPath) {
			t.Fatalf("GetAbsolutePath() error = %v, want %v", err, ErrInvalidLocalPath)
		}
	})
}

func TestResolveLocalRepoPathAdditionalEdgeCases(t *testing.T) {
	t.Parallel()

	basePath := filepath.Join(t.TempDir(), "workspace")

	tests := []struct {
		name     string
		input    string
		basePath string
		want     string
		wantErr  bool
	}{
		{
			name:     "accepts base path itself",
			input:    basePath,
			basePath: basePath,
			want:     basePath,
		},
		{
			name:     "trims surrounding whitespace on valid path",
			input:    "  " + filepath.Join(basePath, "repo") + "  ",
			basePath: basePath,
			want:     filepath.Join(basePath, "repo"),
		},
		{
			name:     "rejects sibling directory sharing prefix",
			input:    filepath.Join(filepath.Dir(basePath), "workspace-other", "repo"),
			basePath: basePath,
			wantErr:  true,
		},
		{
			name:     "rejects NUL byte in path",
			input:    filepath.Join(basePath, "repo\x00evil"),
			basePath: basePath,
			wantErr:  true,
		},
		{
			name:     "rejects relative base path",
			input:    filepath.Join(basePath, "repo"),
			basePath: "workspace",
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveLocalRepoPath(tc.input, tc.basePath)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidLocalPath) {
					t.Fatalf("resolveLocalRepoPath() error = %v, want %v", err, ErrInvalidLocalPath)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveLocalRepoPath() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("resolveLocalRepoPath() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIsValidGitRepoAndPathExists(t *testing.T) {
	t.Parallel()

	t.Run("PathExists", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		if !PathExists(dir) {
			t.Fatalf("PathExists(%q) = false, want true", dir)
		}
		missing := filepath.Join(dir, "missing")
		if PathExists(missing) {
			t.Fatalf("PathExists(%q) = true, want false", missing)
		}
	})

	t.Run("IsValidGitRepo", func(t *testing.T) {
		t.Parallel()

		validRepo := t.TempDir()
		if err := os.MkdirAll(filepath.Join(validRepo, ".git"), 0o750); err != nil {
			t.Fatalf("MkdirAll .git: %v", err)
		}
		if !IsValidGitRepo(validRepo) {
			t.Fatalf("IsValidGitRepo(%q) = false, want true", validRepo)
		}

		gitFileRepo := t.TempDir()
		if err := os.WriteFile(filepath.Join(gitFileRepo, ".git"), []byte("gitdir: ../other\n"), 0o600); err != nil {
			t.Fatalf("WriteFile .git: %v", err)
		}
		if IsValidGitRepo(gitFileRepo) {
			t.Fatalf("IsValidGitRepo(%q) = true for regular .git file, want false", gitFileRepo)
		}

		nonGit := t.TempDir()
		if IsValidGitRepo(nonGit) {
			t.Fatalf("IsValidGitRepo(%q) = true for directory without .git, want false", nonGit)
		}

		missing := filepath.Join(t.TempDir(), "missing")
		if IsValidGitRepo(missing) {
			t.Fatalf("IsValidGitRepo(%q) = true for missing directory, want false", missing)
		}
	})
}
