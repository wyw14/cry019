package domain

import "strings"

func IdempotencyScope(caseFileID, actorID, operation, key string) string {
	parts := []string{caseFileID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
