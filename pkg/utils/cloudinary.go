package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"time"
)

// GenerateCloudinarySignature creates a secure signature for client-side uploads
func GenerateCloudinarySignature(apiSecret string) (string, int64) {
	timestamp := time.Now().Unix()
	stringToSign := fmt.Sprintf("timestamp=%d%s", timestamp, apiSecret)

	hash := sha1.New()
	hash.Write([]byte(stringToSign))
	signature := hex.EncodeToString(hash.Sum(nil))

	return signature, timestamp
}
