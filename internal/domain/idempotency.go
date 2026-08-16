package domain

import "strings"

func IdempotencyScope(caseFileID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
