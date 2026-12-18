// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDecodeMetadataBlob(t *testing.T) {
	t.Parallel()

	paddedBase64 := "  " + base64.StdEncoding.EncodeToString([]byte(`{"type":"root","version":3}`)) + "\n"
	validEnvelopeBytes, err := json.Marshal(map[string]any{
		"payload":    paddedBase64,
		"signatures": []any{},
	})
	if err != nil {
		t.Fatalf("marshal valid envelope: %v", err)
	}
	repoDir, hashes := initTestRepoWithPolicy(t, []testPolicyCommit{
		{
			message: "Add test envelopes",
			author:  "Alice",
			when:    time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC),
			files: map[string]string{
				"root.json":              string(validEnvelopeBytes),
				"bad-envelope.json":      `{not-json`,
				"nonstring-payload.json": `{"payload":123}`,
				"bad-base64.json":        `{"payload":"!!!not-base64!!!"}`,
				"bad-inner-json.json":    encodeEnvelope(t, `{not-json`),
			},
		},
	})
	commitHash := hashes[0].String()

	t.Run("decodes valid DSSE payload with surrounding whitespace", func(t *testing.T) {
		t.Parallel()

		got, err := DecodeMetadataBlob(repoDir, commitHash, "root.json")
		if err != nil {
			t.Fatalf("DecodeMetadataBlob() unexpected error: %v", err)
		}
		if got["type"] != "root" {
			t.Errorf("got[type] = %v, want %q", got["type"], "root")
		}
		if got["version"] != float64(3) {
			t.Errorf("got[version] = %v, want 3", got["version"])
		}
	})

	errorCases := []struct {
		name     string
		repoPath string
		commit   string
		file     string
		wantErr  string
	}{
		{
			name:     "nonexistent repository path",
			repoPath: filepath.Join(t.TempDir(), "missing"),
			commit:   commitHash,
			file:     "root.json",
			wantErr:  "failed to open repository",
		},
		{
			name:     "unknown commit hash",
			repoPath: repoDir,
			commit:   strings.Repeat("0", 40),
			file:     "root.json",
			wantErr:  "failed to get commit",
		},
		{
			name:     "missing metadata file in commit",
			repoPath: repoDir,
			commit:   commitHash,
			file:     "targets.json",
			wantErr:  "not found in commit",
		},
		{
			name:     "malformed envelope JSON",
			repoPath: repoDir,
			commit:   commitHash,
			file:     "bad-envelope.json",
			wantErr:  "failed to parse envelope JSON",
		},
		{
			name:     "non-string payload field",
			repoPath: repoDir,
			commit:   commitHash,
			file:     "nonstring-payload.json",
			wantErr:  "payload field not found or not a string",
		},
		{
			name:     "invalid base64 payload",
			repoPath: repoDir,
			commit:   commitHash,
			file:     "bad-base64.json",
			wantErr:  "failed to decode base64 payload",
		},
		{
			name:     "invalid decoded payload JSON",
			repoPath: repoDir,
			commit:   commitHash,
			file:     "bad-inner-json.json",
			wantErr:  "failed to parse decoded JSON",
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := DecodeMetadataBlob(tc.repoPath, tc.commit, tc.file)
			if err == nil {
				t.Fatalf("DecodeMetadataBlob() expected error containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}
