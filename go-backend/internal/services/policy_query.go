// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"path/filepath"
	"strings"

	"github.com/gittuf/visualizer/go-backend/internal/models"
)

type policyRole struct {
	name         string
	paths        []string
	principalIDs []string
	threshold    int
	terminating  bool
}

const (
	allowRuleName   = "gittuf-allow-rule"
	targetsRoleName = "targets"
)

func QueryPolicy(root, targets models.MetadataResponse, branch, changedPath string) models.PolicyQueryResponse {
	return QueryPolicyWithDelegations(root, targets, nil, branch, changedPath)
}

// QueryPolicyWithDelegations answers a policy query the way gittuf's
// FindVerifiersForPath does. delegated maps the name of each delegated policy
// file to its decoded metadata. The rules of every rule file are walked depth
// first, the last rule of each file (the allow rule) is never treated as a
// verifier, and a delegated policy file is only entered through a rule that
// matches the queried path.
func QueryPolicyWithDelegations(root, targets models.MetadataResponse, delegated map[string]models.MetadataResponse, branch, changedPath string) models.PolicyQueryResponse {
	principalNames := buildPolicyPrincipalNames(root, targets)
	for _, metadata := range delegated {
		addPolicyPrincipalNames(principalNames, metadata)
	}

	matchedRule := changedPath
	requiredApprovals := 0
	authorizedUsers := []string{}
	hasSpecificMatch := false
	allowRuleMatched := false
	allowRuleApprovals := 0

	ruleFileGroups := [][]policyRole{buildPolicyRoles(targets)}
	seenRuleFiles := map[string]bool{targetsRoleName: true}

	for len(ruleFileGroups) > 0 {
		ruleFile := ruleFileGroups[0]
		ruleFileGroups = ruleFileGroups[1:]

		// The allow rule closes every rule file, so only the rules before it
		// can protect a path.
		rules := ruleFile
		if len(rules) > 0 {
			allowRule := rules[len(rules)-1]
			rules = rules[:len(rules)-1]
			if allowRule.name == allowRuleName && roleMatches(allowRule, branch, changedPath) {
				allowRuleMatched = true
				allowRuleApprovals = allowRule.threshold
			}
		}

		for _, role := range rules {
			if !roleMatches(role, branch, changedPath) {
				continue
			}

			hasSpecificMatch = true
			if role.name != "" {
				matchedRule = role.name
			}

			if role.threshold > requiredApprovals {
				requiredApprovals = role.threshold
			}

			for _, principalID := range role.principalIDs {
				if principalID == "" {
					continue
				}
				authorizedUsers = append(authorizedUsers, principalNames[principalID])
			}

			delegatedMetadata, isDelegated := delegated[role.name]
			if !isDelegated || seenRuleFiles[role.name] {
				continue
			}
			seenRuleFiles[role.name] = true

			// Put the delegated rule file in front so it is searched depth first.
			ruleFileGroups = append([][]policyRole{buildPolicyRoles(delegatedMetadata)}, ruleFileGroups...)

			if role.terminating {
				// A terminating delegation stops the search in this rule file.
				break
			}
		}
	}

	// Only a path that no rule protects falls through to the allow rule.
	if !hasSpecificMatch && allowRuleMatched {
		matchedRule = allowRuleName
		requiredApprovals = allowRuleApprovals
		authorizedUsers = append(authorizedUsers, "Anyone")
	}

	return models.PolicyQueryResponse{
		MatchedBranch:     branch,
		MatchedRule:       matchedRule,
		RequiredApprovals: requiredApprovals,
		AuthorizedUsers:   uniquePolicyStrings(authorizedUsers),
	}
}

func roleMatches(role policyRole, branch, changedPath string) bool {
	branchPattern := "git:refs/heads/" + branch
	queryingRef := strings.HasPrefix(changedPath, "git:refs/")
	branchMatched := false
	fileMatched := false
	hasBranchPath := false
	refMatched := false

	for _, path := range role.paths {
		if path == "" {
			continue
		}

		if strings.HasPrefix(path, "git:refs/") {
			if queryingRef {
				if matchesPolicyPath(path, changedPath) {
					refMatched = true
				}
				continue
			}

			if strings.HasPrefix(path, "git:refs/heads/") {
				hasBranchPath = true
				if matchesPolicyPath(path, branchPattern) {
					branchMatched = true
				}
			}
			continue
		}

		if !queryingRef && matchesPolicyPath(path, changedPath) {
			fileMatched = true
		}
	}

	if queryingRef {
		return refMatched
	}

	if !hasBranchPath {
		branchMatched = true
	}

	return branchMatched && fileMatched
}

func matchesPolicyPath(pattern, changedPath string) bool {
	if pattern == "*" {
		return true
	}

	if strings.HasSuffix(pattern, "/**") {
		return strings.HasPrefix(changedPath, strings.TrimSuffix(pattern, "/**")+"/")
	}

	matched, err := filepath.Match(pattern, changedPath)
	return err == nil && matched
}

func buildPolicyRoles(targets models.MetadataResponse) []policyRole {
	delegations, _ := targets["delegations"].(map[string]interface{})
	values, _ := delegations["roles"].([]interface{})
	roles := make([]policyRole, 0, len(values))

	for _, value := range values {
		roleMap, ok := value.(map[string]interface{})
		if !ok {
			continue
		}

		roles = append(roles, policyRole{
			name:         asPolicyString(roleMap["name"]),
			paths:        getPolicyPaths(roleMap),
			principalIDs: getPolicyPrincipalIDs(roleMap),
			threshold:    getPolicyThreshold(roleMap),
			terminating:  asPolicyBool(roleMap["terminating"]),
		})
	}

	return roles
}

func buildPolicyPrincipalNames(root, targets models.MetadataResponse) map[string]string {
	names := map[string]string{}

	if principals, ok := root["principals"].(map[string]interface{}); ok {
		for principalID := range principals {
			names[principalID] = principalID
		}
	}

	addPolicyPrincipalNames(names, targets)

	return names
}

func addPolicyPrincipalNames(names map[string]string, metadata models.MetadataResponse) {
	delegations, _ := metadata["delegations"].(map[string]interface{})
	if principals, ok := delegations["principals"].(map[string]interface{}); ok {
		for principalID, principalValue := range principals {
			name := principalID
			if principal, ok := principalValue.(map[string]interface{}); ok {
				if personID := asPolicyString(principal["personID"]); personID != "" {
					name = personID
				}
			}
			names[principalID] = name
		}
	}
}

func getPolicyPaths(role map[string]interface{}) []string {
	values, _ := role["paths"].([]interface{})
	paths := make([]string, 0, len(values))
	for _, value := range values {
		if path := asPolicyString(value); path != "" {
			paths = append(paths, path)
		}
	}

	return paths
}

func getPolicyPrincipalIDs(role map[string]interface{}) []string {
	values, _ := role["principalIDs"].([]interface{})
	if len(values) == 0 {
		values, _ = role["principalIds"].([]interface{})
	}
	if len(values) == 0 {
		values, _ = role["principalids"].([]interface{})
	}
	if len(values) == 0 {
		values, _ = role["authorizedPrincipalIDs"].([]interface{})
	}
	if len(values) == 0 {
		values, _ = role["authorizedPrincipalIds"].([]interface{})
	}
	if len(values) == 0 {
		values, _ = role["authorizedPrincipals"].([]interface{})
	}
	if len(values) == 0 {
		values, _ = role["principals"].([]interface{})
	}

	principalIDs := make([]string, 0, len(values))
	for _, value := range values {
		switch typed := value.(type) {
		case string:
			principalIDs = append(principalIDs, typed)
		case map[string]interface{}:
			principalIDs = append(principalIDs,
				asPolicyString(typed["id"]),
				asPolicyString(typed["name"]),
				asPolicyString(typed["principalID"]),
				asPolicyString(typed["principalId"]),
				asPolicyString(typed["keyid"]),
			)
		}
	}

	return uniquePolicyStrings(principalIDs)
}

func getPolicyThreshold(role map[string]interface{}) int {
	threshold, _ := role["threshold"].(float64)
	return int(threshold)
}

func asPolicyBool(value interface{}) bool {
	boolValue, _ := value.(bool)
	return boolValue
}

func asPolicyString(value interface{}) string {
	stringValue, _ := value.(string)
	return stringValue
}

func uniquePolicyStrings(values []string) []string {
	unique := make([]string, 0, len(values))
	seen := map[string]bool{}

	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}

	return unique
}
