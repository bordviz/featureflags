package hash

import (
	"fmt"
	"hash/crc32"
)

// GetUserBucket calculates user bucket for feature flag rollout (0-100).
func GetUserBucket(flagKey, userID string) int {
	input := fmt.Sprintf("%s:%s", flagKey, userID)
	hash := crc32.ChecksumIEEE([]byte(input))
	return int(hash % 100)
}
