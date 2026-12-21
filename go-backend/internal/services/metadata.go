// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/gittuf/visualizer/go-backend/internal/models"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Extract and decode a metadata JSON file from a specific commit
func DecodeMetadataBlob(repoPath, commitHash, metadataFilename string) (models.MetadataResponse, error) {
	logger.Sugar.Infof("Decoding %s at %s", metadataFilename, commitHash)

	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open repository: %w", err)
	}

	hash := plumbing.NewHash(commitHash)
	commit, err := repo.CommitObject(hash)
	if err != nil {
		return nil, fmt.Errorf("failed to get commit: %w", err)
	}

	tree, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("failed to get commit tree: %w", err)
	}

	// Locate metadata file
	metadataPath := fmt.Sprintf("metadata/%s", metadataFilename)
	file, err := tree.File(metadataPath)
	if err != nil {
		if errors.Is(err, object.ErrFileNotFound) {
			return nil, fmt.Errorf("file metadata/%s not found in commit: %w", metadataFilename, err)
		}
		return nil, fmt.Errorf("failed to get file: %w", err)
	}

	contents, err := file.Contents()
	if err != nil {
		return nil, fmt.Errorf("failed to read file contents: %w", err)
	}

	var envelope map[string]interface{}
	if err := json.Unmarshal([]byte(contents), &envelope); err != nil {
		return nil, fmt.Errorf("failed to parse envelope JSON: %w", err)
	}

	payloadB64, ok := envelope["payload"].(string)
	if !ok {
		return nil, fmt.Errorf("payload field not found or not a string")
	}

	// Remove any whitespace/newlines from base64 string
	payloadB64 = strings.TrimSpace(payloadB64)

	decodedBytes, err := base64.StdEncoding.DecodeString(payloadB64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 payload: %w", err)
	}

	var decodedJSON models.MetadataResponse
	if err := json.Unmarshal(decodedBytes, &decodedJSON); err != nil {
		return nil, fmt.Errorf("failed to parse decoded JSON: %w", err)
	}

	return decodedJSON, nil
}

// LoadDelegatedPolicies returns the delegated policy files that targets.json
// reaches through its delegations, keyed by rule file name. Each delegated
// policy file is stored in the policy tree as metadata/<name>.json, named after
// the rule that delegates to it. Rules that do not delegate to another policy
// file have no such file and are skipped.
func LoadDelegatedPolicies(repoPath, commitHash string, targets models.MetadataResponse) map[string]models.MetadataResponse {
	delegated := map[string]models.MetadataResponse{}
	pending := []models.MetadataResponse{targets}

	for len(pending) > 0 {
		ruleFile := pending[0]
		pending = pending[1:]

		for _, role := range buildPolicyRoles(ruleFile) {
			name := role.name
			if name == "" || name == allowRuleName || name == targetsRoleName || name == "root" {
				continue
			}
			if _, loaded := delegated[name]; loaded {
				continue
			}
			// A rule file name is a single path element under metadata/.
			if name != path.Base(name) || name == "." || name == ".." || strings.Contains(name, "\\") {
				continue
			}

			metadata, err := DecodeMetadataBlob(repoPath, commitHash, name+".json")
			if err != nil {
				continue
			}

			delegated[name] = metadata
			pending = append(pending, metadata)
		}
	}

	return delegated
}
